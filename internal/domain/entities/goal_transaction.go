package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/domain/enums"

)

type GoalTransaction struct {
	id           string
	goalID       string
	walletID     string
	journalID    *string
	dc           enums.DC
	amount       vo.Money
	balanceAfter vo.Money
	reason       string 
	narration    string
	createdAt    time.Time
}

func NewGoalTransaction(
	id, goalID, walletID string,
	dc enums.DC,
	amount, balanceAfter vo.Money,
	reason string,
) *GoalTransaction {
	return &GoalTransaction{
		id: id, goalID: goalID, walletID: walletID,
		dc: dc, amount: amount, balanceAfter: balanceAfter,
		reason: reason, createdAt: time.Now().UTC(),
	}
}

func (g *GoalTransaction) ID() string             { return g.id }
func (g *GoalTransaction) GoalID() string         { return g.goalID }
func (g *GoalTransaction) WalletID() string       { return g.walletID }
func (g *GoalTransaction) DC() enums.DC              { return g.dc }
func (g *GoalTransaction) Amount() vo.Money       { return g.amount }
func (g *GoalTransaction) BalanceAfter() vo.Money { return g.balanceAfter }
func (g *GoalTransaction) Reason() string         { return g.reason }
func (g *GoalTransaction) JournalID() *string     { return g.journalID }
func (g *GoalTransaction) CreatedAt() time.Time   { return g.createdAt }

func (g *GoalTransaction) LinkJournal(journalID string) { g.journalID = &journalID }
