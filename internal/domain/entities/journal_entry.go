package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/domain/enums"

)

type JournalEntry struct {
	id            string
	journalID     string
	lineNumber    int
	dc            enums.DC
	glAccountID   *vo.GLCode // XOR with walletID
	walletID      *string
	amount        vo.Money
	baseAmount    *vo.Money // in NGN for cross-currency entries
	fxRate        *float64
	balanceBefore *vo.Money
	balanceAfter  *vo.Money
	narration     string
	createdAt     time.Time
}

func NewGLEntry(id, journalID string, line int, dc enums.DC, glAccountID vo.GLCode, amount vo.Money) *JournalEntry {
	return &JournalEntry{
		id: id, journalID: journalID, lineNumber: line,
		dc: dc, glAccountID: &glAccountID,
		amount: amount, createdAt: time.Now().UTC(),
	}
}

func NewWalletJournalEntry(id, journalID string, line int, dc enums.DC, walletID string, amount vo.Money) *JournalEntry {
	return &JournalEntry{
		id: id, journalID: journalID, lineNumber: line,
		dc: dc, walletID: &walletID,
		amount: amount, createdAt: time.Now().UTC(),
	}
}

func (e *JournalEntry) ID() string           { return e.id }
func (e *JournalEntry) JournalID() string    { return e.journalID }
func (e *JournalEntry) LineNumber() int      { return e.lineNumber }
func (e *JournalEntry) DC() enums.DC            { return e.dc }
func (e *JournalEntry) Amount() vo.Money     { return e.amount }
func (e *JournalEntry) GLAccountID() *vo.GLCode { return e.glAccountID }
func (e *JournalEntry) WalletID() *string    { return e.walletID }
func (e *JournalEntry) Narration() string    { return e.narration }
func (e *JournalEntry) IsGLEntry() bool      { return e.glAccountID != nil }
func (e *JournalEntry) IsWalletEntry() bool  { return e.walletID != nil }
func (e *JournalEntry) BalanceBefore() *vo.Money { return e.balanceBefore }
func (e *JournalEntry) BalanceAfter() *vo.Money { return e.balanceAfter }
func (e *JournalEntry) SetNarration(n string) { e.narration = n }

func (e *JournalEntry) SetFX(baseAmount vo.Money, rate float64) {
	e.baseAmount = &baseAmount
	e.fxRate = &rate
}

func (e *JournalEntry) SetBalances(before, after vo.Money) {
	e.balanceBefore = &before
	e.balanceAfter = &after
}
