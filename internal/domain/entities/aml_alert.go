package entities

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
)

type AMLAlert struct {
	id              string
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
	sarID           *string
	metadata        map[string]any
	createdAt       time.Time
	updatedAt       time.Time
}

func NewAMLAlert(
	id, alertRef, customerID, rule, description string,
) *AMLAlert {
	now := time.Now().UTC()
	return &AMLAlert{
		id: id, alertRef: alertRef, customerID: customerID,
		ruleTriggered: rule, description: description,
		status: enums.AlertOpen, createdAt: now, updatedAt: now,
	}
}

func (a *AMLAlert) ID() string                { return a.id }
func (a *AMLAlert) AlertRef() string          { return a.alertRef }
func (a *AMLAlert) CustomerID() string        { return a.customerID }
func (a *AMLAlert) RuleTriggered() string     { return a.ruleTriggered }
func (a *AMLAlert) Status() enums.AlertStatus { return a.status }
func (a *AMLAlert) SARID() *string            { return a.sarID }
func (a *AMLAlert) WalletID() *string         { return a.walletID }
func (a *AMLAlert) RiskScore() *float64       { return a.riskScore }

func (a *AMLAlert) Assign(userID string) {
	now := time.Now().UTC()
	a.assignedTo = &userID
	a.assignedAt = &now
	a.status = enums.AlertUnderReview
	a.updatedAt = now
}

func (a *AMLAlert) Escalate() {
	a.status = enums.AlertEscalated
	a.updatedAt = time.Now().UTC()
}

func (a *AMLAlert) Resolve(resolvedBy, notes string) {
	now := time.Now().UTC()
	a.resolvedBy = &resolvedBy
	a.resolvedAt = &now
	a.resolutionNotes = notes
	a.status = enums.AlertClosed
	a.updatedAt = now
}

func (a *AMLAlert) LinkSAR(sarID string) {
	a.sarID = &sarID
	a.status = enums.AlertSARFiled
	a.updatedAt = time.Now().UTC()
}
