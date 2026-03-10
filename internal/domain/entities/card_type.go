package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type CardTransaction struct {
	id              string
	cardID          string
	walletID        string
	rrn             string
	authCode        string
	stan            string
	issuerTxnID     string
	txnType         string // purchase/refund/reversal/withdrawal
	channel         string // atm/pos/online/contactless
	billingAmount   vo.Money
	txnAmount       vo.Money
	txnCurrency     *vo.CurrencyCode
	fxRate          *float64
	merchantName    string
	merchantID      string
	mcc             string
	merchantCity    string
	merchantCountry vo.CountryCode
	status          vo.PaymentStatus
	isDisputed      bool
	disputeReason   string
	walletTxnID     *string
	authorisedAt    *time.Time
	settledAt       *time.Time
	createdAt       time.Time
}

func NewCardTransaction(
	id, cardID, walletID string,
	txnType, channel string,
	billing, txnAmount vo.Money,
) *CardTransaction {
	return &CardTransaction{
		id: id, cardID: cardID, walletID: walletID,
		txnType: txnType, channel: channel,
		billingAmount: billing, txnAmount: txnAmount,
		status: vo.PayCompleted, createdAt: time.Now().UTC(),
	}
}

func (t *CardTransaction) ID() string               { return t.id }
func (t *CardTransaction) CardID() string           { return t.cardID }
func (t *CardTransaction) WalletID() string         { return t.walletID }
func (t *CardTransaction) BillingAmount() vo.Money  { return t.billingAmount }
func (t *CardTransaction) TxnAmount() vo.Money      { return t.txnAmount }
func (t *CardTransaction) Status() vo.PaymentStatus { return t.status }
func (t *CardTransaction) IsDisputed() bool         { return t.isDisputed }
func (t *CardTransaction) MCC() string              { return t.mcc }
func (t *CardTransaction) RRN() string              { return t.rrn }
func (t *CardTransaction) WalletTxnID() *string     { return t.walletTxnID }

func (t *CardTransaction) SetMerchant(name, id, mcc, city string, country vo.CountryCode) {
	t.merchantName = name
	t.merchantID = id
	t.mcc = mcc
	t.merchantCity = city
	t.merchantCountry = country
}

func (t *CardTransaction) Dispute(reason string) {
	t.isDisputed = true
	t.disputeReason = reason
}

func (t *CardTransaction) LinkWalletTxn(txnID string) { t.walletTxnID = &txnID }
