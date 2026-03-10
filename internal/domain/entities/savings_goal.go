package entities

import (
	"fmt"
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/domain/enums"

)

type SavingsGoal struct {
	id          string
	walletID    string
	customerID  string
	name        string
	emoji       string
	target      vo.Money
	balance     vo.Money
	status      vo.GoalStatus
	glAccountID string
	autoSaveEnabled bool
	autoSaveAmount  *vo.Money
	autoSaveFreq    *enums.Frequency
	nextAutoSaveAt  *time.Time
	isLocked          bool
	lockUntil         *time.Time
	allowEarlyBreak   bool
	earlyBreakPenalty vo.InterestRate 
	interestRate   vo.InterestRate
	interestEarned vo.Money
	startDate   time.Time
	targetDate  *time.Time
	completedAt *time.Time
	brokenAt    *time.Time
	cancelledAt *time.Time
	createdAt time.Time
	updatedAt time.Time
}

func NewSavingsGoal(
	id, walletID, customerID, name string,
	target vo.Money,
	glAccountID string,
) *SavingsGoal {
	now := time.Now().UTC()
	zeroRate, _ := vo.NewInterestRate(0)
	return &SavingsGoal{
		id: id, walletID: walletID, customerID: customerID,
		name: name, target: target,
		balance:           vo.ZeroMoney(target.Currency()),
		interestEarned:    vo.ZeroMoney(target.Currency()),
		status:            vo.GoalActive,
		allowEarlyBreak:   true,
		interestRate:      zeroRate,
		earlyBreakPenalty: zeroRate,
		glAccountID:       glAccountID,
		startDate:         now, createdAt: now, updatedAt: now,
	}
}

func (g *SavingsGoal) ID() string                    { return g.id }
func (g *SavingsGoal) WalletID() string              { return g.walletID }
func (g *SavingsGoal) CustomerID() string            { return g.customerID }
func (g *SavingsGoal) Name() string                  { return g.name }
func (g *SavingsGoal) Emoji() string                 { return g.emoji }
func (g *SavingsGoal) Target() vo.Money              { return g.target }
func (g *SavingsGoal) Balance() vo.Money             { return g.balance }
func (g *SavingsGoal) Status() vo.GoalStatus         { return g.status }
func (g *SavingsGoal) IsLocked() bool                { return g.isLocked }
func (g *SavingsGoal) AllowEarlyBreak() bool         { return g.allowEarlyBreak }
func (g *SavingsGoal) InterestRate() vo.InterestRate { return g.interestRate }
func (g *SavingsGoal) InterestEarned() vo.Money      { return g.interestEarned }
func (g *SavingsGoal) GLAccountID() string           { return g.glAccountID }
func (g *SavingsGoal) AutoSaveEnabled() bool         { return g.autoSaveEnabled }
func (g *SavingsGoal) NextAutoSaveAt() *time.Time    { return g.nextAutoSaveAt }

func (g *SavingsGoal) PercentComplete() float64 {
	if g.target.IsZero() {
		return 0
	}
	return float64(g.balance.MinorUnits()) / float64(g.target.MinorUnits()) * 100
}

func (g *SavingsGoal) Credit(amount vo.Money) error {
	if !g.status.IsOpen() {
		return fmt.Errorf("cannot credit goal in status %s", g.status)
	}
	newBal, err := g.balance.Add(amount)
	if err != nil {
		return err
	}
	g.balance = newBal
	if g.balance.MinorUnits() >= g.target.MinorUnits() {
		now := time.Now().UTC()
		g.status = vo.GoalCompleted
		g.completedAt = &now
	}
	g.updatedAt = time.Now().UTC()
	return nil
}

func (g *SavingsGoal) Debit(amount vo.Money) error {
	if g.isLocked && !g.allowEarlyBreak {
		return fmt.Errorf("goal %s is locked and early break is not permitted", g.id)
	}
	newBal, err := g.balance.Subtract(amount)
	if err != nil {
		return err
	}
	g.balance = newBal
	g.updatedAt = time.Now().UTC()
	return nil
}

func (g *SavingsGoal) Break() error {
	if !g.allowEarlyBreak {
		return fmt.Errorf("early break not permitted for goal %s", g.id)
	}
	now := time.Now().UTC()
	g.status = vo.GoalBroken
	g.brokenAt = &now
	g.updatedAt = now
	return nil
}

func (g *SavingsGoal) Cancel() {
	now := time.Now().UTC()
	g.status = vo.GoalCancelled
	g.cancelledAt = &now
	g.updatedAt = now
}

func (g *SavingsGoal) AccrueInterest(earned vo.Money) error {
	newEarned, err := g.interestEarned.Add(earned)
	if err != nil {
		return err
	}
	g.interestEarned = newEarned
	g.updatedAt = time.Now().UTC()
	return nil
}
