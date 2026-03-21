package aggregates

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	types "github.com/victorotene80/core_banking/internal/domain/events/types"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type Payment struct {
	*AggregateRoot
	paymentRef          vo.PaymentRef
	direction           enums.PaymentDirection
	channelID           string
	status              vo.PaymentStatus
	debitWalletID       *string
	creditWalletID      *string
	customerID          *string
	beneficiaryName     string
	beneficiaryAccount  string
	beneficiaryBankCode string
	beneficiaryBankName string
	currency            vo.CurrencyCode
	amount              vo.Money
	feeAmount           vo.Money
	vatAmount           vo.Money
	totalDebitAmount    vo.Money
	isCrossCurrency     bool
	creditCurrency      *vo.CurrencyCode
	fxRate              *float64
	creditAmount        *vo.Money
	narration           string
	initiatedBy         *string
	channel             string
	deviceID            string
	ipAddress           string
	providerRef         string
	externalRef         string
	submittedAt         *time.Time
	completedAt         *time.Time
	failedAt            *time.Time
	failureReason       string
	retryCount          int
	journalID           *string
	rawRequest          map[string]any
	rawResponse         map[string]any
	valueDate           time.Time
	metadata            map[string]any
	statusHistory       []types.PaymentStatusEvent
	pinVerifiedAt       *time.Time
	createdAt           time.Time
	updatedAt           time.Time
}

func NewPaymentAggregate(
	id string,
	ref vo.PaymentRef,
	direction enums.PaymentDirection,
	channelID string,
	currency vo.CurrencyCode,
	amount, fee, vat, totalDebit vo.Money,
) *Payment {
	now := time.Now().UTC()

	p := &Payment{
		AggregateRoot:    NewAggregateRoot(id, 0),
		paymentRef:       ref,
		direction:        direction,
		channelID:        channelID,
		status:           vo.PayInitiated,
		currency:         currency,
		amount:           amount,
		feeAmount:        fee,
		vatAmount:        vat,
		totalDebitAmount: totalDebit,
		valueDate:        now,
		createdAt:        now,
		updatedAt:        now,
	}

	p.RaiseEvent(types.NewPaymentInitiatedEvent(
		id,
		string(ref),
		string(direction),
		amount.MajorUnits(),
		string(currency),
	))

	return p
}

func ReconstitutePaymentAggregate(
	id string,
	version int,
	ref vo.PaymentRef,
	direction enums.PaymentDirection,
	channelID string,
	status vo.PaymentStatus,
	currency vo.CurrencyCode,
	amount, fee, vat, totalDebit vo.Money,
	pinVerifiedAt *time.Time,
	createdAt, updatedAt time.Time,
) *Payment {
	return &Payment{
		AggregateRoot:    NewAggregateRoot(id, version),
		paymentRef:       ref,
		direction:        direction,
		channelID:        channelID,
		status:           status,
		currency:         currency,
		amount:           amount,
		feeAmount:        fee,
		vatAmount:        vat,
		totalDebitAmount: totalDebit,
		pinVerifiedAt:    pinVerifiedAt,
		createdAt:        createdAt,
		updatedAt:        updatedAt,
	}
}

func (p *Payment) PaymentRef() vo.PaymentRef                 { return p.paymentRef }
func (p *Payment) Direction() enums.PaymentDirection         { return p.direction }
func (p *Payment) ChannelID() string                         { return p.channelID }
func (p *Payment) Status() vo.PaymentStatus                  { return p.status }
func (p *Payment) DebitWalletID() *string                    { return p.debitWalletID }
func (p *Payment) CreditWalletID() *string                   { return p.creditWalletID }
func (p *Payment) CustomerID() *string                       { return p.customerID }
func (p *Payment) Currency() vo.CurrencyCode                 { return p.currency }
func (p *Payment) Amount() vo.Money                          { return p.amount }
func (p *Payment) FeeAmount() vo.Money                       { return p.feeAmount }
func (p *Payment) VATAmount() vo.Money                       { return p.vatAmount }
func (p *Payment) TotalDebitAmount() vo.Money                { return p.totalDebitAmount }
func (p *Payment) IsCrossCurrency() bool                     { return p.isCrossCurrency }
func (p *Payment) CreditCurrency() *vo.CurrencyCode          { return p.creditCurrency }
func (p *Payment) FXRate() *float64                          { return p.fxRate }
func (p *Payment) CreditAmount() *vo.Money                   { return p.creditAmount }
func (p *Payment) Narration() string                         { return p.narration }
func (p *Payment) InitiatedBy() *string                      { return p.initiatedBy }
func (p *Payment) ProviderRef() string                       { return p.providerRef }
func (p *Payment) ExternalRef() string                       { return p.externalRef }
func (p *Payment) FailureReason() string                     { return p.failureReason }
func (p *Payment) RetryCount() int                           { return p.retryCount }
func (p *Payment) JournalID() *string                        { return p.journalID }
func (p *Payment) ValueDate() time.Time                      { return p.valueDate }
func (p *Payment) StatusHistory() []types.PaymentStatusEvent { return p.statusHistory }
func (p *Payment) CompletedAt() *time.Time                   { return p.completedAt }
func (p *Payment) FailedAt() *time.Time                      { return p.failedAt }
func (p *Payment) SetExternalRef(ref string) {
	p.externalRef = ref
}
func (p *Payment) SetProviderRef(ref string) {
	p.providerRef = ref
	p.updatedAt = time.Now().UTC()
}

func (p *Payment) Transition(
	next vo.PaymentStatus,
	reason string,
	changedBy *string,
	eventID string,
) error {
	if !p.status.CanTransitionTo(next) {
		return fmt.Errorf(
			"payment %s cannot transition from %s to %s",
			p.paymentRef,
			p.status,
			next,
		)
	}

	old := p.status
	p.status = next
	now := time.Now().UTC()
	p.updatedAt = now

	switch next {
	case vo.PayCompleted:
		p.completedAt = &now
	case vo.PayFailed:
		p.failedAt = &now
		p.failureReason = reason
	}

	historyEvent := types.PaymentStatusEvent{
		ID:               eventID,
		PaymentID:        p.ID(),
		OldStatus:        &old,
		NewStatus:        next,
		Reason:           reason,
		ProviderResponse: nil,
		ChangedBy:        changedBy,
		CreatedAt:        now,
	}

	p.statusHistory = append(p.statusHistory, historyEvent)

	p.RaiseEvent(types.NewPaymentStatusChangedEvent(
		p.ID(),
		string(old),
		string(next),
		reason,
	))

	return nil
}

func (p *Payment) RequiresPINVerification() bool {
	return p.direction == enums.DirectionOutbound
}

func (p *Payment) RecordPINVerified() {
	now := time.Now().UTC()
	p.pinVerifiedAt = &now
}

func (p *Payment) PINVerifiedAt() *time.Time { return p.pinVerifiedAt }

func (p *Payment) Submit(providerRef string) error {
	if err := p.Transition(vo.PayPending, "submitted to provider", nil, ""); err != nil {
		return err
	}

	now := time.Now().UTC()
	p.providerRef = providerRef
	p.submittedAt = &now
	return nil
}

func (p *Payment) Complete(journalID, externalRef string) error {
	// Guard: only a pending or processing payment can be completed
	// via the callback path (outbound). For inbound we use LinkJournal
	// directly after transitioning, so this path is outbound-only.
	if p.status != vo.PayPending && p.status != vo.PayProcessing {
		return fmt.Errorf(
			"payment %s cannot be completed from status %s",
			p.paymentRef, p.status,
		)
	}

	if err := p.Transition(vo.PayCompleted, "payment completed", nil, uuid.NewString()); err != nil {
		return err
	}

	p.journalID = &journalID
	p.externalRef = externalRef

	p.RaiseEvent(types.NewPaymentCompletedEvent(
		p.ID(),
		string(p.paymentRef),
		p.amount.MajorUnits(),
		string(p.currency),
		externalRef,
	))

	return nil
}

func (p *Payment) IncrementRetry() {
	p.retryCount++
	p.updatedAt = time.Now().UTC()
}

func (p *Payment) SetWallets(debitWalletID, creditWalletID *string) {
	p.debitWalletID = debitWalletID
	p.creditWalletID = creditWalletID
}

func (p *Payment) SetCustomer(customerID string) {
	p.customerID = &customerID
}

func (p *Payment) SetBeneficiary(name, account, bankCode, bankName string) {
	p.beneficiaryName = name
	p.beneficiaryAccount = account
	p.beneficiaryBankCode = bankCode
	p.beneficiaryBankName = bankName
}

func (p *Payment) SetCrossCurrency(
	creditCurrency vo.CurrencyCode,
	rate float64,
	creditAmount vo.Money,
) {
	p.isCrossCurrency = true
	p.creditCurrency = &creditCurrency
	p.fxRate = &rate
	p.creditAmount = &creditAmount
}

func (p *Payment) Fail(reason string) error {
	if err := p.Transition(vo.PayFailed, reason, nil, uuid.NewString()); err != nil {
		return fmt.Errorf("fail payment: %w", err)
	}
	return nil
}

func (p *Payment) SetInitiationContext(initiatedBy, channel, deviceID, ip string) {
	p.initiatedBy = &initiatedBy
	p.channel = channel
	p.deviceID = deviceID
	p.ipAddress = ip
}

func (p *Payment) SetNarration(narration string) {
	p.narration = narration
}

func (p *Payment) LoadChildren(history []types.PaymentStatusEvent) {
	p.statusHistory = history
}

func (p *Payment) LinkJournal(journalID string) {
	p.journalID = &journalID
	p.updatedAt = time.Now().UTC()
}
