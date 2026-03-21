package persistence

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/infrastructure/persistence/models"
)

type PgxCustomerRepository struct{ pool *pgxpool.Pool }

func NewPgxCustomerRepository(pool *pgxpool.Pool) *PgxCustomerRepository {
	return &PgxCustomerRepository{pool: pool}
}

// customerCols — identity.customers columns in scan order.
const customerCols = `
    c.id, c.customer_number, c.party_id,
    c.status, c.kyc_tier, c.kyc_upgraded_at, c.kyc_expires_at,
    c.risk_rating, c.risk_reviewed_at,
    c.is_pep, c.is_sanctioned,
    c.referral_code, c.referred_by_id, c.acquisition_channel,
    c.onboarded_at, c.app_version_at_signup, c.device_fingerprint,
    c.suspended_at, c.suspension_reason,
    c.closed_at, c.close_reason,
    c.created_at, c.updated_at, c.deleted_at`

// partyCols — identity.parties columns in scan order.
const partyCols = `
    p.id, p.party_type,
    p.first_name, p.middle_name, p.last_name,
    p.date_of_birth, p.gender, p.nationality,
    p.legal_name, p.registration_number, p.tax_id,
    p.email, p.phone, p.auth_user_id,
    p.created_at, p.updated_at, p.deleted_at`

const selectCustomerWithParty = `
    SELECT ` + customerCols + `, ` + partyCols + `
    FROM identity.customers c
    JOIN identity.parties p ON p.id = c.party_id`

// ─────────────────────────────────────────────────────────────────────────────
// Scan helpers
// ─────────────────────────────────────────────────────────────────────────────

func scanCustomerWithParty(row pgx.Row) (*models.CustomerModel, *models.PartyModel, error) {
	var c models.CustomerModel
	var p models.PartyModel
	err := row.Scan(
		// customer
		&c.ID, &c.CustomerNumber, &c.PartyID,
		&c.Status, &c.KYCTier, &c.KYCUpgradedAt, &c.KYCExpiresAt,
		&c.RiskRating, &c.RiskReviewedAt,
		&c.IsPEP, &c.IsSanctioned,
		&c.ReferralCode, &c.ReferredByID, &c.AcquisitionChannel,
		&c.OnboardedAt, &c.AppVersionAtSignup, &c.DeviceFingerprint,
		&c.SuspendedAt, &c.SuspensionReason,
		&c.ClosedAt, &c.CloseReason,
		&c.CreatedAt, &c.UpdatedAt, &c.DeletedAt,
		// party
		&p.ID, &p.PartyType,
		&p.FirstName, &p.MiddleName, &p.LastName,
		&p.DateOfBirth, &p.Gender, &p.Nationality,
		&p.LegalName, &p.RegistrationNumber, &p.TaxID,
		&p.Email, &p.Phone, &p.AuthUserID,
		&p.CreatedAt, &p.UpdatedAt, &p.DeletedAt,
	)
	if err != nil {
		return nil, nil, err
	}
	return &c, &p, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Model → Aggregate conversion
// ─────────────────────────────────────────────────────────────────────────────

// partyFromModel converts a PartyModel to a Party entity using
// entities.ReconstituteParty (defined in party_restore.go).
//
// The Party entity stores email and phone as value types (not pointers),
// so we convert NullString → vo.Email / vo.Phone, defaulting to the zero
// value when the DB column is NULL.
func partyFromModel(m *models.PartyModel) *entities.Party {
	// Email and Phone are stored as non-pointer vo types on the entity.
	// A NULL DB value becomes the zero value "".
	var email vo.Email
	if m.Email.Valid {
		email = vo.Email(m.Email.String)
	}
	var phone vo.Phone
	if m.Phone.Valid {
		phone = vo.Phone(m.Phone.String)
	}

	var authUserID *string
	if m.AuthUserID.Valid {
		s := m.AuthUserID.String
		authUserID = &s
	}

	var dob *time.Time
	if m.DateOfBirth.Valid {
		t := m.DateOfBirth.Time
		dob = &t
	}

	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return entities.ReconstituteParty(
		m.ID,
		enums.PartyType(m.PartyType),
		m.FirstName.String, m.MiddleName.String, m.LastName.String,
		dob,
		m.Gender.String,      // empty string when NULL — ReconstituteParty handles this
		m.Nationality.String, // empty string when NULL
		m.LegalName.String, m.RegistrationNumber.String, m.TaxID.String,
		email, phone, authUserID,
		m.CreatedAt, m.UpdatedAt, deletedAt,
	)
}

// customerFromModels builds the full Customer aggregate from DB models and
// pre-loaded child collections.
func customerFromModels(
	cm *models.CustomerModel,
	pm *models.PartyModel,
	addresses []entities.AddressRecord,
	docs []entities.IdentityDocument,
	nok []entities.NextOfKin,
) (*aggregates.Customer, error) {
	party := partyFromModel(pm)

	var deletedAt *time.Time
	if cm.DeletedAt.Valid {
		t := cm.DeletedAt.Time
		deletedAt = &t
	}

	c := aggregates.ReconstituteCustomerAggregate(
		cm.ID, 0,
		vo.CustomerNumber(cm.CustomerNumber),
		party,
		enums.CustomerStatus(cm.Status),
		vo.KYCTier(cm.KYCTier),
		vo.RiskRating(cm.RiskRating),
		cm.IsPEP, cm.IsSanctioned,
		cm.CreatedAt, cm.UpdatedAt,
		deletedAt,
	)

	// ── Restore fields omitted from ReconstituteCustomerAggregate ────────────

	var kycUpgradedAt, kycExpiresAt *time.Time
	if cm.KYCUpgradedAt.Valid {
		t := cm.KYCUpgradedAt.Time
		kycUpgradedAt = &t
	}
	if cm.KYCExpiresAt.Valid {
		t := cm.KYCExpiresAt.Time
		kycExpiresAt = &t
	}
	c.RestoreKYCDates(kycUpgradedAt, kycExpiresAt)

	var riskReviewedAt *time.Time
	if cm.RiskReviewedAt.Valid {
		t := cm.RiskReviewedAt.Time
		riskReviewedAt = &t
	}
	c.RestoreRiskReviewedAt(riskReviewedAt)

	var referralCode *vo.CustomerNumber
	if cm.ReferralCode.Valid {
		rc := vo.CustomerNumber(cm.ReferralCode.String)
		referralCode = &rc
	}
	var referredByID *string
	if cm.ReferredByID.Valid {
		s := cm.ReferredByID.String
		referredByID = &s
	}
	c.RestoreReferral(referralCode, referredByID)

	if cm.AcquisitionChannel.Valid {
		c.RestoreAcquisition(cm.AcquisitionChannel.String)
	}

	var onboardedAt *time.Time
	if cm.OnboardedAt.Valid {
		t := cm.OnboardedAt.Time
		onboardedAt = &t
	}
	c.RestoreOnboardedAt(onboardedAt)

	c.RestoreDeviceInfo(cm.AppVersionAtSignup.String, cm.DeviceFingerprint.String)

	var suspendedAt *time.Time
	if cm.SuspendedAt.Valid {
		t := cm.SuspendedAt.Time
		suspendedAt = &t
	}
	c.RestoreSuspension(suspendedAt, cm.SuspensionReason.String)

	var closedAt *time.Time
	if cm.ClosedAt.Valid {
		t := cm.ClosedAt.Time
		closedAt = &t
	}
	c.RestoreClosure(closedAt, cm.CloseReason.String)

	c.LoadChildren(addresses, docs, nok)
	return c, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Repository methods
// ─────────────────────────────────────────────────────────────────────────────

func (r *PgxCustomerRepository) GetByID(ctx context.Context, id string) (*aggregates.Customer, error) {
	q := ChooseQuerier(ctx, r.pool)
	cm, pm, err := scanCustomerWithParty(q.QueryRow(ctx,
		selectCustomerWithParty+` WHERE c.id = $1 AND c.deleted_at IS NULL`, id,
	))
	if err != nil {
		return nil, fmt.Errorf("customer GetByID %s: %w", id, err)
	}
	return r.hydrateChildren(ctx, cm, pm)
}

func (r *PgxCustomerRepository) GetByCustomerNumber(
	ctx context.Context, n vo.CustomerNumber,
) (*aggregates.Customer, error) {
	q := ChooseQuerier(ctx, r.pool)
	cm, pm, err := scanCustomerWithParty(q.QueryRow(ctx,
		selectCustomerWithParty+` WHERE c.customer_number = $1 AND c.deleted_at IS NULL`,
		string(n),
	))
	if err != nil {
		return nil, fmt.Errorf("customer GetByCustomerNumber %s: %w", n, err)
	}
	return r.hydrateChildren(ctx, cm, pm)
}

func (r *PgxCustomerRepository) GetByAuthUserID(
	ctx context.Context, authUserID string,
) (*aggregates.Customer, error) {
	q := ChooseQuerier(ctx, r.pool)
	cm, pm, err := scanCustomerWithParty(q.QueryRow(ctx,
		selectCustomerWithParty+` WHERE p.auth_user_id = $1 AND c.deleted_at IS NULL`,
		authUserID,
	))
	if err != nil {
		return nil, fmt.Errorf("customer GetByAuthUserID %s: %w", authUserID, err)
	}
	return r.hydrateChildren(ctx, cm, pm)
}

func (r *PgxCustomerRepository) ExistsByEmail(ctx context.Context, email vo.Email) (bool, error) {
	q := ChooseQuerier(ctx, r.pool)
	var exists bool
	err := q.QueryRow(ctx, `
        SELECT EXISTS(
            SELECT 1
            FROM identity.parties p
            JOIN identity.customers c ON c.party_id = p.id
            WHERE p.email = $1
              AND c.deleted_at IS NULL
              AND p.deleted_at IS NULL
        )`, string(email),
	).Scan(&exists)
	return exists, err
}

func (r *PgxCustomerRepository) Save(ctx context.Context, c *aggregates.Customer) error {
	q := ChooseQuerier(ctx, r.pool)

	p := c.Party()

	// Party email and phone are value types on the entity (vo.Email, vo.Phone),
	// not pointers, so we pass their string values directly.
	// nullableString converts empty string → nil so the DB stores NULL for
	// optional fields that were never set.
	emailStr := nullableString(string(p.Email().String()))
	phoneStr := nullableString(string(p.Phone().String()))

	// 1. Upsert party row.
	_, err := q.Exec(ctx, `
        INSERT INTO identity.parties (
            id, party_type,
            first_name, middle_name, last_name,
            email, phone, auth_user_id,
            created_at, updated_at
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW(),NOW())
        ON CONFLICT (id) DO UPDATE SET
            first_name  = EXCLUDED.first_name,
            middle_name = EXCLUDED.middle_name,
            last_name   = EXCLUDED.last_name,
            email       = EXCLUDED.email,
            phone       = EXCLUDED.phone,
            updated_at  = NOW()`,
		p.ID(), string(p.PartyType()),
		nullableString(p.FirstName()),
		nullableString(p.MiddleName()),
		nullableString(p.LastName()),
		emailStr, phoneStr,
		p.AuthUserID(), // already *string — nil becomes NULL
	)
	if err != nil {
		return fmt.Errorf("customer Save party %s: %w", p.ID(), err)
	}

	// 2. Upsert customer row.
	var referralCode *string
	if rc := c.ReferralCode(); rc != nil {
		s := rc.String()
		referralCode = &s
	}

	_, err = q.Exec(ctx, `
        INSERT INTO identity.customers (
            id, customer_number, party_id,
            status, kyc_tier, risk_rating,
            is_pep, is_sanctioned,
            referral_code, referred_by_id, acquisition_channel,
            onboarded_at,
            suspended_at, suspension_reason,
            closed_at, close_reason,
            created_at, updated_at
        ) VALUES (
            $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,NOW(),NOW()
        )
        ON CONFLICT (id) DO UPDATE SET
            status            = EXCLUDED.status,
            kyc_tier          = EXCLUDED.kyc_tier,
            risk_rating       = EXCLUDED.risk_rating,
            is_pep            = EXCLUDED.is_pep,
            is_sanctioned     = EXCLUDED.is_sanctioned,
            referral_code     = EXCLUDED.referral_code,
            onboarded_at      = EXCLUDED.onboarded_at,
            suspended_at      = EXCLUDED.suspended_at,
            suspension_reason = EXCLUDED.suspension_reason,
            closed_at         = EXCLUDED.closed_at,
            close_reason      = EXCLUDED.close_reason,
            updated_at        = NOW()`,
		c.ID(), string(c.CustomerNumber().String()), c.PartyID(),
		string(c.Status()), string(c.KYCTier()), string(c.RiskRating()),
		c.IsPEP(), c.IsSanctioned(),
		referralCode,
		c.ReferredByID(),
		nullableString(c.AcquisitionChannel()),
		c.OnboardedAt(),
		c.SuspendedAt(), nullableString(c.SuspensionReason()),
		c.ClosedAt(), nullableString(c.CloseReason()),
	)
	if err != nil {
		return fmt.Errorf("customer Save %s: %w", c.ID(), err)
	}

	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Child loading
// ─────────────────────────────────────────────────────────────────────────────

func (r *PgxCustomerRepository) hydrateChildren(
	ctx context.Context,
	cm *models.CustomerModel,
	pm *models.PartyModel,
) (*aggregates.Customer, error) {
	addresses, err := r.loadAddresses(ctx, pm.ID)
	if err != nil {
		return nil, err
	}
	docs, err := r.loadDocuments(ctx, pm.ID)
	if err != nil {
		return nil, err
	}
	nok, err := r.loadNextOfKin(ctx, cm.ID)
	if err != nil {
		return nil, err
	}
	return customerFromModels(cm, pm, addresses, docs, nok)
}

func (r *PgxCustomerRepository) loadAddresses(
	ctx context.Context, partyID string,
) ([]entities.AddressRecord, error) {
	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx, `
        SELECT id, party_id, address_type, is_primary,
               line1, line2, city, state_province, postal_code, country_code,
               is_verified, verified_at, created_at, updated_at
        FROM identity.addresses
        WHERE party_id = $1
        ORDER BY is_primary DESC, created_at`,
		partyID,
	)
	if err != nil {
		return nil, fmt.Errorf("loadAddresses %s: %w", partyID, err)
	}
	defer rows.Close()

	var result []entities.AddressRecord
	for rows.Next() {
		var m models.AddressModel
		if err := rows.Scan(
			&m.ID, &m.PartyID, &m.AddressType, &m.IsPrimary,
			&m.Line1, &m.Line2, &m.City, &m.StateProvince, &m.PostalCode, &m.CountryCode,
			&m.IsVerified, &m.VerifiedAt, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("loadAddresses scan: %w", err)
		}

		// vo.NewAddress signature:
		//   NewAddress(addrType enums.AddressType, line1, city string,
		//              country CountryCode, isPrimary bool) (Address, error)
		addr, err := vo.NewAddress(
			enums.AddressType(m.AddressType),
			m.Line1,
			m.City,
			vo.CountryCode(m.CountryCode),
			m.IsPrimary,
		)
		if err != nil {
			return nil, fmt.Errorf("loadAddresses %s build address: %w", m.ID, err)
		}

		// Restore optional fields that are not in the constructor.
		if m.Line2.Valid {
			addr = addr.WithLine2(m.Line2.String)
		}
		if m.StateProvince.Valid {
			addr = addr.WithState(m.StateProvince.String)
		}
		if m.PostalCode.Valid {
			addr = addr.WithPostalCode(m.PostalCode.String)
		}
		if m.IsVerified && m.VerifiedAt.Valid {
			addr = addr.Verify(m.VerifiedAt.Time)
		}

		rec := entities.NewAddressRecord(m.ID, m.PartyID, addr)
		result = append(result, *rec)
	}
	return result, rows.Err()
}

func (r *PgxCustomerRepository) loadDocuments(
	ctx context.Context, partyID string,
) ([]entities.IdentityDocument, error) {
	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx, `
        SELECT id, party_id, document_type, document_number,
               bvn_phone, bvn_dob, issuing_country, expiry_date,
               is_primary, verification_status, verified_at,
               provider, provider_ref, provider_response,
               front_image_ref, back_image_ref, selfie_image_ref,
               ocr_data, created_at, updated_at
        FROM identity.documents
        WHERE party_id = $1
        ORDER BY is_primary DESC, created_at`,
		partyID,
	)
	if err != nil {
		return nil, fmt.Errorf("loadDocuments %s: %w", partyID, err)
	}
	defer rows.Close()

	var result []entities.IdentityDocument
	for rows.Next() {
		var m models.DocumentModel
		if err := rows.Scan(
			&m.ID, &m.PartyID, &m.DocumentType, &m.DocumentNumber,
			&m.BVNPhone, &m.BVNDOB, &m.IssuingCountry, &m.ExpiryDate,
			&m.IsPrimary, &m.VerificationStatus, &m.VerifiedAt,
			&m.Provider, &m.ProviderRef, &m.ProviderResponse,
			&m.FrontImageRef, &m.BackImageRef, &m.SelfieImageRef,
			&m.OCRData, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("loadDocuments scan: %w", err)
		}

		doc := entities.NewIdentityDocument(
			m.ID, m.PartyID,
			enums.IDDocType(m.DocumentType),
			m.DocumentNumber, m.IsPrimary,
		)

		switch enums.DocVerificationStatus(m.VerificationStatus) {
		case enums.DocVerified:
			if m.VerifiedAt.Valid {
				resp, _ := unmarshalJSONB(m.ProviderResponse)
				doc.MarkVerified(m.Provider.String, m.ProviderRef.String, resp)
			}
		case enums.DocFailed:
			resp, _ := unmarshalJSONB(m.ProviderResponse)
			doc.MarkFailed(m.Provider.String, m.ProviderRef.String, resp)
		}

		if m.FrontImageRef.Valid || m.BackImageRef.Valid || m.SelfieImageRef.Valid {
			doc.SetImageRefs(
				m.FrontImageRef.String,
				m.BackImageRef.String,
				m.SelfieImageRef.String,
			)
		}

		result = append(result, *doc)
	}
	return result, rows.Err()
}

func (r *PgxCustomerRepository) loadNextOfKin(
	ctx context.Context, customerID string,
) ([]entities.NextOfKin, error) {
	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx, `
        SELECT id, customer_id, full_name, relationship,
               phone, email, percentage_share, created_at, updated_at
        FROM identity.next_of_kin
        WHERE customer_id = $1
        ORDER BY created_at`,
		customerID,
	)
	if err != nil {
		return nil, fmt.Errorf("loadNextOfKin %s: %w", customerID, err)
	}
	defer rows.Close()

	var result []entities.NextOfKin
	for rows.Next() {
		var m models.NextOfKinModel
		if err := rows.Scan(
			&m.ID, &m.CustomerID, &m.FullName, &m.Relationship,
			&m.Phone, &m.Email, &m.PercentageShare,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("loadNextOfKin scan: %w", err)
		}

		share, err := vo.NewPercentageShare(m.PercentageShare)
		if err != nil {
			return nil, fmt.Errorf("nok %s percentage_share: %w", m.ID, err)
		}

		nok := entities.NewNextOfKin(
			m.ID, m.CustomerID, m.FullName, m.Relationship, share,
		)

		// Phone and Email on NextOfKin are *vo.Phone / *vo.Email pointers.
		var phone *vo.Phone
		var email *vo.Email
		if m.Phone.Valid && m.Phone.String != "" {
			p := vo.Phone(m.Phone.String)
			phone = &p
		}
		if m.Email.Valid && m.Email.String != "" {
			e := vo.Email(m.Email.String)
			email = &e
		}
		if phone != nil || email != nil {
			nok.SetContact(phone, email)
		}

		result = append(result, *nok)
	}
	return result, rows.Err()
}