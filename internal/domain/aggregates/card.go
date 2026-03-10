package aggregates

import (
	"errors"
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	types "github.com/victorotene80/core_banking/internal/domain/events/types"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

const maxPINAttempts = 3

type Card struct {
	*AggregateRoot

	walletID   string
	customerID string
	cardType   enums.CardType
	network    enums.CardNetwork
	status     vo.CardStatus

	maskedPAN vo.MaskedPAN
	cardToken string
	cardName  string
	expiry    vo.CardExpiry

	issuer       string
	issuerCardID string

	spendLimits vo.SpendLimits

	atmEnabled         bool
	posEnabled         bool
	onlineEnabled      bool
	intlEnabled        bool
	contactlessEnabled bool

	deliveryAddressID *string

	activatedAt    *time.Time
	frozenAt       *time.Time
	freezeReason   string
	pinSetAt       *time.Time
	pinFailedCount int
	expiredAt      *time.Time
	cancelledAt    *time.Time
	cancelReason   string

	transactions []entities.CardTransaction

	createdAt time.Time
	updatedAt time.Time
}

func NewCardAggregate(
	id, walletID, customerID string,
	cardType enums.CardType,
	network enums.CardNetwork,
	maskedPAN vo.MaskedPAN,
	token string,
	expiry vo.CardExpiry,
) *Card {
	now := time.Now().UTC()

	c := &Card{
		AggregateRoot:      NewAggregateRoot(id, 0),
		walletID:           walletID,
		customerID:         customerID,
		cardType:           cardType,
		network:            network,
		status:             vo.CardStatusPending,
		maskedPAN:          maskedPAN,
		cardToken:          token,
		expiry:             expiry,
		atmEnabled:         true,
		posEnabled:         true,
		onlineEnabled:      true,
		intlEnabled:        false,
		contactlessEnabled: true,
		createdAt:          now,
		updatedAt:          now,
	}

	c.RaiseEvent(types.NewCardIssuedEvent(
		id,
		walletID,
		customerID,
		string(cardType),
		string(network),
	))

	return c
}

func ReconstituteCardAggregate(
	id string,
	version int,
	walletID string,
	customerID string,
	cardType enums.CardType,
	network enums.CardNetwork,
	status vo.CardStatus,
	maskedPAN vo.MaskedPAN,
	token string,
	expiry vo.CardExpiry,
	createdAt time.Time,
	updatedAt time.Time,
) *Card {
	return &Card{
		AggregateRoot: NewAggregateRoot(id, version),
		walletID:      walletID,
		customerID:    customerID,
		cardType:      cardType,
		network:       network,
		status:        status,
		maskedPAN:     maskedPAN,
		cardToken:     token,
		expiry:        expiry,
		createdAt:     createdAt,
		updatedAt:     updatedAt,
	}
}

func (c *Card) ID() string                               { return c.AggregateRoot.ID() }
func (c *Card) WalletID() string                         { return c.walletID }
func (c *Card) CustomerID() string                       { return c.customerID }
func (c *Card) CardType() enums.CardType                 { return c.cardType }
func (c *Card) Network() enums.CardNetwork               { return c.network }
func (c *Card) Status() vo.CardStatus                    { return c.status }
func (c *Card) MaskedPAN() vo.MaskedPAN                  { return c.maskedPAN }
func (c *Card) CardToken() string                        { return c.cardToken }
func (c *Card) Expiry() vo.CardExpiry                    { return c.expiry }
func (c *Card) SpendLimits() vo.SpendLimits              { return c.spendLimits }
func (c *Card) PINFailedCount() int                      { return c.pinFailedCount }
func (c *Card) Transactions() []entities.CardTransaction { return c.transactions }

func (c *Card) CanAuthorise() error {
	if c.expiry.IsExpired() {
		return errors.New("card is expired")
	}
	if !c.status.CanAuthorise() {
		return fmt.Errorf("card is %s — cannot authorise", c.status)
	}
	return nil
}

func (c *Card) Activate() error {
	if c.status != vo.CardStatusPending {
		return fmt.Errorf("card can only be activated from pending status; current: %s", c.status)
	}
	now := time.Now().UTC()
	c.status = vo.CardStatusActive
	c.activatedAt = &now
	c.updatedAt = now

	c.RaiseEvent(types.NewCardActivatedEvent(
		c.ID(),
		now.Format(time.RFC3339),
	))

	return nil
}

func (c *Card) Freeze(reason string) error {
	if c.status != vo.CardStatusActive {
		return fmt.Errorf("can only freeze an active card; current: %s", c.status)
	}
	now := time.Now().UTC()
	c.status = vo.CardStatusFrozen
	c.frozenAt = &now
	c.freezeReason = reason
	c.updatedAt = now

	c.RaiseEvent(types.NewCardFrozenEvent(
		c.ID(),
		reason,
		now.Format(time.RFC3339),
	))

	return nil
}

func (c *Card) Unfreeze() error {
	if c.status != vo.CardStatusFrozen {
		return fmt.Errorf("can only unfreeze a frozen card; current: %s", c.status)
	}
	now := time.Now().UTC()
	c.status = vo.CardStatusActive
	c.frozenAt = nil
	c.freezeReason = ""
	c.updatedAt = now

	c.RaiseEvent(types.NewCardUnfrozenEvent(
		c.ID(),
		now.Format(time.RFC3339),
	))

	return nil
}

func (c *Card) Block() error {
	if c.status == vo.CardStatusCancelled || c.status == vo.CardStatusExpired {
		return fmt.Errorf("cannot block a %s card", c.status)
	}
	now := time.Now().UTC()
	c.status = vo.CardStatusBlocked
	c.updatedAt = now

	c.RaiseEvent(types.NewCardBlockedEvent(
		c.ID(),
		"card blocked",
		c.pinFailedCount,
		now.Format(time.RFC3339),
	))

	return nil
}

func (c *Card) Cancel(reason string) error {
	if c.status == vo.CardStatusCancelled {
		return errors.New("card is already cancelled")
	}
	now := time.Now().UTC()
	c.status = vo.CardStatusCancelled
	c.cancelledAt = &now
	c.cancelReason = reason
	c.updatedAt = now

	c.RaiseEvent(types.NewCardCancelledEvent(
		c.ID(),
		reason,
		now.Format(time.RFC3339),
	))

	return nil
}

func (c *Card) RecordPINFailure() error {
	c.pinFailedCount++
	if c.pinFailedCount >= maxPINAttempts {
		return c.Block()
	}
	c.updatedAt = time.Now().UTC()
	return nil
}

func (c *Card) SetPIN() {
	now := time.Now().UTC()
	c.pinSetAt = &now
	c.pinFailedCount = 0
	c.updatedAt = now
}

func (c *Card) UpdateSpendLimits(limits vo.SpendLimits) {
	c.spendLimits = limits
	c.updatedAt = time.Now().UTC()
}

func (c *Card) RecordTransaction(txn entities.CardTransaction) {
	c.transactions = append(c.transactions, txn)
	c.updatedAt = time.Now().UTC()
}

func (c *Card) SetIssuerDetails(issuer, issuerCardID, cardName string) {
	c.issuer = issuer
	c.issuerCardID = issuerCardID
	c.cardName = cardName
	c.updatedAt = time.Now().UTC()
}
