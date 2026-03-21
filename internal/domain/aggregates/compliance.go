package aggregates

import (
	"errors"
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	types "github.com/victorotene80/core_banking/internal/domain/events/types"
)

type AMLCase struct {
	*AggregateRoot

	alertRef        string
	customerID      string
	walletID        *string
	walletTxnID     *string
	ruleTriggered   string
	description     string
	riskScore       *float64
	status          enums.AlertStatus
	assignedTo      *string
	assignedAt      *time.Time
	resolvedAt      *time.Time
	resolvedBy      *string
	resolutionNotes string

	sar   *entities.SAR
	sarID *string

	screeningRecords []entities.ScreeningRecord

	metadata  map[string]any
	createdAt time.Time
	updatedAt time.Time
}

func NewComplianceAggregate(
	id, alertRef, customerID, rule, description string,
) *AMLCase {
	now := time.Now().UTC()

	c := &AMLCase{
		AggregateRoot: NewAggregateRoot(id, 0),
		alertRef:      alertRef,
		customerID:    customerID,
		ruleTriggered: rule,
		description:   description,
		status:        enums.AlertOpen,
		createdAt:     now,
		updatedAt:     now,
	}

	c.RaiseEvent(types.NewAMLAlertRaisedEvent(
		id,
		alertRef,
		customerID,
		rule,
	))

	return c
}

func ReconstituteComplianceAggregate(
	id string,
	version int,
	alertRef, customerID, rule, description string,
	status enums.AlertStatus,
	createdAt, updatedAt time.Time,
) *AMLCase {
	return &AMLCase{
		AggregateRoot: NewAggregateRoot(id, version),
		alertRef:      alertRef,
		customerID:    customerID,
		ruleTriggered: rule,
		description:   description,
		status:        status,
		createdAt:     createdAt,
		updatedAt:     updatedAt,
	}
}

func (a *AMLCase) AlertRef() string                             { return a.alertRef }
func (a *AMLCase) CustomerID() string                           { return a.customerID }
func (a *AMLCase) WalletID() *string                            { return a.walletID }
func (a *AMLCase) RuleTriggered() string                        { return a.ruleTriggered }
func (a *AMLCase) Status() enums.AlertStatus                    { return a.status }
func (a *AMLCase) RiskScore() *float64                          { return a.riskScore }
func (a *AMLCase) AssignedTo() *string                          { return a.assignedTo }
func (a *AMLCase) SAR() *entities.SAR                           { return a.sar }
func (a *AMLCase) SARID() *string                               { return a.sarID }
func (a *AMLCase) ScreeningRecords() []entities.ScreeningRecord { return a.screeningRecords }
func (a *AMLCase) CreatedAt() time.Time                         { return a.createdAt }
func (a *AMLCase) UpdatedAt() time.Time                         { return a.updatedAt }
func (a *AMLCase) WalletTxnID() *string                         { return a.walletTxnID }
func (a *AMLCase) AssignedAt() *time.Time                       { return a.assignedAt }
func (a *AMLCase) ResolvedAt() *time.Time                       { return a.resolvedAt }
func (a *AMLCase) ResolvedBy() *string                          { return a.resolvedBy }
func (a *AMLCase) ResolutionNotes() string                      { return a.resolutionNotes }
func (a *AMLCase) Description() string                          { return a.description }

func (a *AMLCase) RestoreContext(walletID, walletTxnID *string, riskScore *float64) {
	a.walletID = walletID
	a.walletTxnID = walletTxnID
	a.riskScore = riskScore
}

func (a *AMLCase) RestoreAssignment(assignedTo *string, assignedAt *time.Time) {
	a.assignedTo = assignedTo
	a.assignedAt = assignedAt
}

func (a *AMLCase) RestoreResolution(resolvedAt *time.Time, resolvedBy *string, notes string) {
	a.resolvedAt = resolvedAt
	a.resolvedBy = resolvedBy
	a.resolutionNotes = notes
}

func (a *AMLCase) RestoreSARID(sarID *string) {
	a.sarID = sarID
}

func (a *AMLCase) SetContext(walletID, walletTxnID *string, riskScore *float64) {
	a.walletID = walletID
	a.walletTxnID = walletTxnID
	a.riskScore = riskScore
	a.updatedAt = time.Now().UTC()
}

func (a *AMLCase) Assign(analystID string) error {
	if a.status == enums.AlertClosed || a.status == enums.AlertSARFiled {
		return fmt.Errorf("cannot assign a %s alert", a.status)
	}

	now := time.Now().UTC()
	a.assignedTo = &analystID
	a.assignedAt = &now
	a.status = enums.AlertUnderReview
	a.updatedAt = now
	return nil
}

func (a *AMLCase) Escalate() error {
	if a.status != enums.AlertUnderReview {
		return fmt.Errorf("can only escalate an alert under review; current: %s", a.status)
	}

	a.status = enums.AlertEscalated
	a.updatedAt = time.Now().UTC()
	return nil
}

func (a *AMLCase) Resolve(resolvedBy, notes string) error {
	if a.status != enums.AlertUnderReview && a.status != enums.AlertEscalated {
		return fmt.Errorf("cannot resolve alert in status %s", a.status)
	}

	now := time.Now().UTC()
	a.resolvedBy = &resolvedBy
	a.resolvedAt = &now
	a.resolutionNotes = notes
	a.status = enums.AlertClosed
	a.updatedAt = now

	a.RaiseEvent(types.NewAMLAlertResolvedEvent(
		a.ID(),
		a.alertRef,
		notes,
	))

	return nil
}

// FileSAR attaches a Suspicious Activity Report to this alert.
func (a *AMLCase) FileSAR(sar entities.SAR) error {
	if a.sar != nil {
		return errors.New("a SAR has already been filed for this alert")
	}

	sarID := sar.ID()
	a.sar = &sar
	a.sarID = &sarID
	a.status = enums.AlertSARFiled
	a.updatedAt = time.Now().UTC()

	a.RaiseEvent(types.NewSARFiledEvent(
		a.ID(),
		a.alertRef,
		sar.SARRef(),
		a.customerID,
	))

	return nil
}

func (a *AMLCase) AddScreeningRecord(rec entities.ScreeningRecord) {
	a.screeningRecords = append(a.screeningRecords, rec)
	a.updatedAt = time.Now().UTC()
}

func (a *AMLCase) LoadChildren(records []entities.ScreeningRecord, sar *entities.SAR) {
	a.screeningRecords = records
	a.sar = sar
	if sar != nil {
		id := sar.ID()
		a.sarID = &id
	}
}
