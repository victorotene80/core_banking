package entities

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type WalletTransaction struct {
	id                  string
	txnRef              vo.TxnRef
	walletID            string
	journalEntryID      *string
	entryKind           enums.EntryKind
	dc                  enums.DC
	amount              vo.Money
	feeAmount           vo.Money
	balanceBefore       vo.Money
	balanceAfter        vo.Money
	status              vo.PaymentStatus
	narration           string
	counterpartyName    string
	counterpartyAccount string
	counterpartyBank    string
	channel             string
	initiatedAt         time.Time
	postedAt            *time.Time
	failedAt            *time.Time
	failureReason       string
	isReversal          bool
	reversedTxnID       *string
	metadata            map[string]any
	createdAt           time.Time
}

func NewWalletTransaction(
	id string,
	txnRef vo.TxnRef,
	walletID string,
	kind enums.EntryKind,
	dc enums.DC,
	amount, fee, before, after vo.Money,
) *WalletTransaction {
	now := time.Now().UTC()
	return &WalletTransaction{
		id: id, txnRef: txnRef, walletID: walletID,
		entryKind: kind, dc: dc,
		amount: amount, feeAmount: fee,
		balanceBefore: before, balanceAfter: after,
		status:      vo.PayInitiated,
		initiatedAt: now, createdAt: now,
	}
}

func (t *WalletTransaction) ID() string                 { return t.id }
func (t *WalletTransaction) TxnRef() vo.TxnRef          { return t.txnRef }
func (t *WalletTransaction) WalletID() string           { return t.walletID }
func (t *WalletTransaction) EntryKind() enums.EntryKind { return t.entryKind }
func (t *WalletTransaction) DC() enums.DC               { return t.dc }
func (t *WalletTransaction) Amount() vo.Money           { return t.amount }
func (t *WalletTransaction) FeeAmount() vo.Money        { return t.feeAmount }
func (t *WalletTransaction) BalanceBefore() vo.Money    { return t.balanceBefore }
func (t *WalletTransaction) BalanceAfter() vo.Money     { return t.balanceAfter }
func (t *WalletTransaction) Status() vo.PaymentStatus   { return t.status }
func (t *WalletTransaction) IsReversal() bool           { return t.isReversal }
func (t *WalletTransaction) PostedAt() *time.Time       { return t.postedAt }
func (t *WalletTransaction) JournalEntryID() *string    { return t.journalEntryID }

func (t *WalletTransaction) SetCounterparty(name, account, bank string) {
	t.counterpartyName = name
	t.counterpartyAccount = account
	t.counterpartyBank = bank
}

func (t *WalletTransaction) Post(entryID string) {
	now := time.Now().UTC()
	t.status = vo.PayCompleted
	t.postedAt = &now
	t.journalEntryID = &entryID
}

func (t *WalletTransaction) Fail(reason string) {
	now := time.Now().UTC()
	t.status = vo.PayFailed
	t.failedAt = &now
	t.failureReason = reason
}
