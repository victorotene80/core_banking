package entities

import (
	"time"

	"fmt"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type GLAccount struct {
	id             string
	glCode         vo.GLCode
	name           string
	description    string
	parentID       *string
	level          int
	accountType    enums.GLAccountType
	balanceType    enums.BalanceType
	currencyCode   *vo.CurrencyCode
	isLeaf         bool
	isSystem       bool
	isActive       bool
	currentBalance vo.Money
	lastPostedAt   *time.Time
	createdAt      time.Time
	updatedAt      time.Time
}

func NewGLAccount(
	id string,
	glCode vo.GLCode,
	name string,
	accountType enums.GLAccountType,
	//balanceType enums.BalanceType,
	level int,
	isLeaf, isSystem bool,
	currency vo.CurrencyCode,
) *GLAccount {
	now := time.Now().UTC()
	return &GLAccount{
		id: id, glCode: glCode, name: name,
		accountType: accountType, //balanceType: balanceType,
		level:       level, isLeaf: isLeaf, isSystem: isSystem,
		isActive:       true,
		currentBalance: vo.ZeroMoney(currency),
		createdAt:      now, updatedAt: now,
	}
}

func (g *GLAccount) ID() string                       { return g.id }
func (g *GLAccount) GLCode() vo.GLCode                { return g.glCode }
func (g *GLAccount) Name() string                     { return g.name }
func (g *GLAccount) AccountType() enums.GLAccountType { return g.accountType }
func (g *GLAccount) ParentID() *string                { return g.parentID }
func (g *GLAccount) Level() int                       { return g.level }
func (g *GLAccount) IsLeaf() bool                     { return g.isLeaf }
func (g *GLAccount) IsSystem() bool                   { return g.isSystem }
func (g *GLAccount) IsActive() bool                   { return g.isActive }
func (g *GLAccount) CurrentBalance() vo.Money         { return g.currentBalance }
func (g *GLAccount) LastPostedAt() *time.Time         { return g.lastPostedAt }
func (g *GLAccount) RestoreCurrentBalance(balance vo.Money) {
	g.currentBalance = balance
}
func (g *GLAccount) RestoreIsActive(active bool) {
	g.isActive = active
}
func (g *GLAccount) RestoreLastPostedAt(t *time.Time) {
	g.lastPostedAt = t
}
func (g *GLAccount) RestoreTimestamps(createdAt, updatedAt time.Time) {
	g.createdAt = createdAt
	g.updatedAt = updatedAt
}

func (g *GLAccount) RestoreBalanceType(bt enums.BalanceType) {
	g.balanceType = bt
}

func (g *GLAccount) CanPost() error {
	if !g.isLeaf {
		return fmt.Errorf("GL %s (%s) is a summary account — post to a leaf", g.glCode, g.name)
	}
	if !g.isActive {
		return fmt.Errorf("GL account %s is inactive", g.glCode)
	}
	return nil
}

func (g *GLAccount) ApplyPosting(dc enums.DC, amount vo.Money) error {
	if err := g.CanPost(); err != nil {
		return err
	}

	// Use the enum's IsDebitNormal() instead of a switch on balanceType —
	// single source of truth for normal balance direction.
	normalIsDebit := g.glCode.IsDebitNormal()
	increases := (dc == enums.Debit && normalIsDebit) || (dc == enums.Credit && !normalIsDebit)

	var err error
	if increases {
		g.currentBalance, err = g.currentBalance.Add(amount)
	} else {
		g.currentBalance, err = g.currentBalance.Subtract(amount)
	}
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	g.lastPostedAt = &now
	g.updatedAt = now
	return nil
}
