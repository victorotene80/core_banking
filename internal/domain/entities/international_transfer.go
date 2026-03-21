package entities

import (
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type InternationalTransfer struct {
	id                   string
	paymentID            string
	corridorID           string
	sourceJournalID      string
	sourceCurrency       vo.CurrencyCode
	grossDebitMinor      int64
	feeMinor             int64
	spreadMinor          int64
	netSourceMinor       int64
	destJournalID        string
	destCurrency         vo.CurrencyCode
	creditMinor          int64
	fxRate               float64
	disbursementProvider string
	providerRef          string
	status               enums.IntlTransferStatus
	rebalanceID          *string
	disbursedAt          *time.Time
	failedAt             *time.Time
	failureReason        string
	createdAt            time.Time
	updatedAt            time.Time
}

func NewInternationalTransfer(
	id, paymentID, corridorID string,
	sourceJournalID string, sourceCurrency vo.CurrencyCode,
	grossDebitMinor, feeMinor, spreadMinor, netSourceMinor int64,
	destJournalID string, destCurrency vo.CurrencyCode,
	creditMinor int64,
	fxRate float64,
) *InternationalTransfer {
	now := time.Now().UTC()
	return &InternationalTransfer{
		id:              id,
		paymentID:       paymentID,
		corridorID:      corridorID,
		sourceJournalID: sourceJournalID,
		sourceCurrency:  sourceCurrency,
		grossDebitMinor: grossDebitMinor,
		feeMinor:        feeMinor,
		spreadMinor:     spreadMinor,
		netSourceMinor:  netSourceMinor,
		destJournalID:   destJournalID,
		destCurrency:    destCurrency,
		creditMinor:     creditMinor,
		fxRate:          fxRate,
		status:          enums.IntlTransferSourceJournaled,
		createdAt:       now,
		updatedAt:       now,
	}
}

func (t *InternationalTransfer) ID() string                       { return t.id }
func (t *InternationalTransfer) PaymentID() string                { return t.paymentID }
func (t *InternationalTransfer) CorridorID() string               { return t.corridorID }
func (t *InternationalTransfer) SourceJournalID() string          { return t.sourceJournalID }
func (t *InternationalTransfer) DestJournalID() string            { return t.destJournalID }
func (t *InternationalTransfer) GrossDebitMinor() int64           { return t.grossDebitMinor }
func (t *InternationalTransfer) FeeMinor() int64                  { return t.feeMinor }
func (t *InternationalTransfer) SpreadMinor() int64               { return t.spreadMinor }
func (t *InternationalTransfer) NetSourceMinor() int64            { return t.netSourceMinor }
func (t *InternationalTransfer) CreditMinor() int64               { return t.creditMinor }
func (t *InternationalTransfer) FXRate() float64                  { return t.fxRate }
func (t *InternationalTransfer) Status() enums.IntlTransferStatus { return t.status }
func (t *InternationalTransfer) RebalanceID() *string             { return t.rebalanceID }
func (t *InternationalTransfer) DisbursementProvider() string     { return t.disbursementProvider }
func (t *InternationalTransfer) ProviderRef() string              { return t.providerRef }
func (t *InternationalTransfer) SourceCurrency() string           { return t.sourceCurrency.String() }
func (t *InternationalTransfer) DestCurrency() string             { return t.destCurrency.String() }
func (t *InternationalTransfer) FailureReason() string            { return t.failureReason }

func (t *InternationalTransfer) MarkQueued(providerCode string) error {
	if t.status != enums.IntlTransferSourceJournaled {
		return fmt.Errorf("cannot queue disbursement from status %s", t.status)
	}
	t.disbursementProvider = providerCode
	t.status = enums.IntlTransferDisbursementQueued
	t.updatedAt = time.Now().UTC()
	return nil
}

func (t *InternationalTransfer) MarkDisbursed(providerRef string) error {
	if t.status != enums.IntlTransferDisbursementQueued {
		return fmt.Errorf("cannot mark disbursed from status %s", t.status)
	}
	now := time.Now().UTC()
	t.providerRef = providerRef
	t.status = enums.IntlTransferDisbursed
	t.disbursedAt = &now
	t.updatedAt = now
	return nil
}

func (t *InternationalTransfer) MarkFailed(reason string) error {
	if t.status == enums.IntlTransferDisbursed || t.status == enums.IntlTransferReversed {
		return fmt.Errorf("cannot fail a %s transfer", t.status)
	}
	now := time.Now().UTC()
	t.status = enums.IntlTransferFailed
	t.failureReason = reason
	t.failedAt = &now
	t.updatedAt = now
	return nil
}

func (t *InternationalTransfer) MarkReversed() error {
	if t.status != enums.IntlTransferFailed {
		return fmt.Errorf("can only reverse a failed transfer; current: %s", t.status)
	}
	t.status = enums.IntlTransferReversed
	t.updatedAt = time.Now().UTC()
	return nil
}

func (t *InternationalTransfer) LinkRebalance(rebalanceID string) {
	t.rebalanceID = &rebalanceID
	t.updatedAt = time.Now().UTC()
}
