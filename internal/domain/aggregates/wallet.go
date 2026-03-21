package aggregates

import (
	"errors"
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	types "github.com/victorotene80/core_banking/internal/domain/events/types"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type Wallet struct {
	*AggregateRoot

	walletNumber      vo.WalletNumber
	customerID        string
	productID         string
	currency          vo.CurrencyCode
	ledgerBalance     vo.Money 
	availableBalance  vo.Money 
	blockedBalance    vo.Money 
	currentBalanceCap *vo.Money
	currentDailyCap   *vo.Money
	status            vo.WalletStatus
	frozenAt          *time.Time
	frozenReason      string
	closedAt          *time.Time
	closeReason       string
	allowDebit        bool
	allowCredit       bool
	pushNotifications bool
	glAccountID       vo.GLCode
	openedAt          time.Time
	lastTxnAt         *time.Time
	virtualAccounts   []entities.VirtualAccount
	holds             []entities.WalletHold
	savingsGoals      []entities.SavingsGoal
	transactions      []entities.WalletTransaction
	accruals          []entities.InterestAccrual
	createdAt         time.Time
	updatedAt         time.Time
	deletedAt         *time.Time
}

func NewWalletAggregate(
	id string,
	number vo.WalletNumber,
	customerID, productID string,
	currency vo.CurrencyCode,
	glAccountID vo.GLCode,
) *Wallet {
	now := time.Now().UTC()
	zero := vo.ZeroMoney(currency)

	w := &Wallet{
		AggregateRoot:     NewAggregateRoot(id, 0),
		walletNumber:      number,
		customerID:        customerID,
		productID:         productID,
		currency:          currency,
		ledgerBalance:     zero,
		availableBalance:  zero,
		blockedBalance:    zero,
		status:            vo.WalletActive,
		allowDebit:        true,
		allowCredit:       true,
		pushNotifications: true,
		glAccountID:       glAccountID,
		openedAt:          now,
		createdAt:         now,
		updatedAt:         now,
	}

	w.RaiseEvent(types.NewWalletOpenedEvent(
		id,
		string(number),
		customerID,
		string(currency),
	))

	return w
}

func ReconstituteWalletAggregate(
	id string,
	version int,
	number vo.WalletNumber,
	customerID, productID string,
	currency vo.CurrencyCode,
	ledger, available, blocked vo.Money,
	status vo.WalletStatus,
	allowDebit, allowCredit bool,
	glAccountID vo.GLCode,
	openedAt, createdAt, updatedAt time.Time,
	deletedAt *time.Time,
) *Wallet {
	w := &Wallet{
		AggregateRoot:    NewAggregateRoot(id, version),
		walletNumber:     number,
		customerID:       customerID,
		productID:        productID,
		currency:         currency,
		ledgerBalance:    ledger,
		availableBalance: available,
		blockedBalance:   blocked,
		status:           status,
		allowDebit:       allowDebit,
		allowCredit:      allowCredit,
		glAccountID:      glAccountID,
		openedAt:         openedAt,
		createdAt:        createdAt,
		updatedAt:        updatedAt,
		deletedAt:        deletedAt,
	}

	return w
}

func (w *Wallet) WalletNumber() vo.WalletNumber              { return w.walletNumber }
func (w *Wallet) CustomerID() string                         { return w.customerID }
func (w *Wallet) ProductID() string                          { return w.productID }
func (w *Wallet) Currency() vo.CurrencyCode                  { return w.currency }
func (w *Wallet) LedgerBalance() vo.Money                    { return w.ledgerBalance }
func (w *Wallet) AvailableBalance() vo.Money                 { return w.availableBalance }
func (w *Wallet) BlockedBalance() vo.Money                   { return w.blockedBalance }
func (w *Wallet) CurrentBalanceCap() *vo.Money               { return w.currentBalanceCap }
func (w *Wallet) CurrentDailyCap() *vo.Money                 { return w.currentDailyCap }
func (w *Wallet) Status() vo.WalletStatus                    { return w.status }
func (w *Wallet) AllowDebit() bool                           { return w.allowDebit }
func (w *Wallet) AllowCredit() bool                          { return w.allowCredit }
func (w *Wallet) GLAccountID() vo.GLCode                     { return w.glAccountID }
func (w *Wallet) OpenedAt() time.Time                        { return w.openedAt }
func (w *Wallet) LastTxnAt() *time.Time                      { return w.lastTxnAt }
func (w *Wallet) VirtualAccounts() []entities.VirtualAccount { return w.virtualAccounts }
func (w *Wallet) SavingsGoals() []entities.SavingsGoal       { return w.savingsGoals }
func (w *Wallet) Transactions() []entities.WalletTransaction { return w.transactions }
func (w *Wallet) Accruals() []entities.InterestAccrual       { return w.accruals }
func (w *Wallet) IsDeleted() bool                            { return w.deletedAt != nil }
func (w *Wallet) FrozenAt() *time.Time    { return w.frozenAt }
func (w *Wallet) FrozenReason() string    { return w.frozenReason }
func (w *Wallet) ClosedAt() *time.Time    { return w.closedAt }
func (w *Wallet) CloseReason() string     { return w.closeReason }
func (w *Wallet) PushNotifications() bool { return w.pushNotifications }

// ActiveHolds returns only the unreleased holds.
func (w *Wallet) ActiveHolds() []entities.WalletHold {
	var out []entities.WalletHold
	for _, h := range w.holds {
		if !h.IsReleased() {
			out = append(out, h)
		}
	}
	return out
}

// SpendableBalance is availableBalance minus blockedBalance.
func (w *Wallet) SpendableBalance() (vo.Money, error) {
	return w.availableBalance.Subtract(w.blockedBalance)
}

// GuardDebit validates that a debit of the given amount is permissible.
func (w *Wallet) GuardDebit(amount vo.Money) error {
	if !w.allowDebit {
		return fmt.Errorf("wallet %s has debits disabled", w.walletNumber)
	}
	if !w.status.CanDebit() {
		return fmt.Errorf("wallet %s is %s — debits not permitted", w.walletNumber, w.status)
	}

	spendable, err := w.SpendableBalance()
	if err != nil {
		return err
	}
	if spendable.LessThan(amount) {
		return fmt.Errorf(
			"insufficient funds in wallet %s: spendable=%s, required=%s",
			w.walletNumber,
			spendable,
			amount,
		)
	}
	return nil
}

// GuardCredit validates that a credit of the given amount is permissible,
// including the KYC balance cap check.
func (w *Wallet) GuardCredit(amount vo.Money) error {
	if !w.allowCredit {
		return fmt.Errorf("wallet %s has credits disabled", w.walletNumber)
	}
	if !w.status.CanCredit() {
		return fmt.Errorf("wallet %s is %s — credits not permitted", w.walletNumber, w.status)
	}

	if w.currentBalanceCap != nil {
		projected, err := w.ledgerBalance.Add(amount)
		if err != nil {
			return err
		}
		if projected.GreaterThan(*w.currentBalanceCap) {
			return fmt.Errorf(
				"credit would exceed balance cap of %s for wallet %s",
				w.currentBalanceCap,
				w.walletNumber,
			)
		}
	}

	return nil
}

func (w *Wallet) ApplyCredit(amount vo.Money) error {
	newLedger, err := w.ledgerBalance.Add(amount)
	if err != nil {
		return err
	}

	newAvailable, err := w.availableBalance.Add(amount)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	w.ledgerBalance = newLedger
	w.availableBalance = newAvailable
	w.lastTxnAt = &now
	w.updatedAt = now

	w.RaiseEvent(types.NewWalletCreditedEvent(
		w.ID(),
		amount.MajorUnits(),
		string(amount.Currency()),
		newLedger.MajorUnits(),
	))

	return nil
}

// ApplyDebit updates balances after a ledger debit has been posted.
func (w *Wallet) ApplyDebit(amount vo.Money) error {
	newLedger, err := w.ledgerBalance.Subtract(amount)
	if err != nil {
		return err
	}

	newAvailable, err := w.availableBalance.Subtract(amount)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	w.ledgerBalance = newLedger
	w.availableBalance = newAvailable
	w.lastTxnAt = &now
	w.updatedAt = now

	w.RaiseEvent(types.NewWalletDebitedEvent(
		w.ID(),
		amount.MajorUnits(),
		string(amount.Currency()),
		newLedger.MajorUnits(),
	))

	return nil
}

// PlaceHold reserves funds without posting a ledger entry.
func (w *Wallet) PlaceHold(hold *entities.WalletHold) error {
	if hold == nil {
		return fmt.Errorf("hold is nil")
	}

	if err := w.GuardDebit(hold.Amount()); err != nil {
		return fmt.Errorf("cannot place hold: %w", err)
	}

	newBlocked, err := w.blockedBalance.Add(hold.Amount())
	if err != nil {
		return err
	}

	w.blockedBalance = newBlocked
	w.holds = append(w.holds, *hold)
	w.updatedAt = time.Now().UTC()
	return nil
}

// ReleaseHold frees previously blocked funds.
func (w *Wallet) ReleaseHold(holdID string, releasedBy vo.Actor) error {
	for i := range w.holds {
		if w.holds[i].ID() == holdID {
			if err := w.holds[i].Release(releasedBy); err != nil {
				return err
			}

			newBlocked, err := w.blockedBalance.Subtract(w.holds[i].Amount())
			if err != nil {
				return err
			}

			w.blockedBalance = newBlocked
			w.updatedAt = time.Now().UTC()
			return nil
		}
	}

	return fmt.Errorf("hold %s not found on wallet %s", holdID, w.walletNumber)
}

// AddVirtualAccount attaches a NUBAN inbound pipe.
func (w *Wallet) AddVirtualAccount(va entities.VirtualAccount) error {
	if va.IsPrimary() {
		for _, existing := range w.virtualAccounts {
			if existing.IsPrimary() && existing.IsActive() {
				return fmt.Errorf("wallet %s already has an active primary virtual account", w.walletNumber)
			}
		}
	}

	w.virtualAccounts = append(w.virtualAccounts, va)
	w.updatedAt = time.Now().UTC()

	w.RaiseEvent(types.NewVirtualAccountAddedEvent(
		w.ID(),
		string(va.AccountNumber()),
		va.BankName(),
		va.IsPrimary(),
	))

	return nil
}

// OpenGoal attaches a new savings goal to this wallet.
func (w *Wallet) OpenGoal(goal entities.SavingsGoal) error {
	if !w.status.CanDebit() {
		return fmt.Errorf("cannot open goal on wallet in status %s", w.status)
	}

	w.savingsGoals = append(w.savingsGoals, goal)
	w.updatedAt = time.Now().UTC()

	w.RaiseEvent(types.NewGoalOpenedEvent(
		w.ID(),
		goal.ID(),
		goal.Name(),
		goal.Target().MajorUnits(),
		string(goal.Target().Currency()),
	))

	return nil
}

// Freeze blocks debits but leaves credits open.
func (w *Wallet) Freeze(reason string) error {
	if w.status != vo.WalletActive {
		return fmt.Errorf("cannot freeze wallet in status %s", w.status)
	}

	now := time.Now().UTC()
	w.status = vo.WalletFrozen
	w.frozenAt = &now
	w.frozenReason = reason
	w.updatedAt = now

	w.RaiseEvent(types.NewWalletFrozenEvent(
		w.ID(),
		reason,
	))

	return nil
}

// Unfreeze restores a frozen wallet to active.
func (w *Wallet) Unfreeze() error {
	if w.status != vo.WalletFrozen {
		return fmt.Errorf("cannot unfreeze wallet in status %s", w.status)
	}

	w.status = vo.WalletActive
	w.frozenAt = nil
	w.frozenReason = ""
	w.updatedAt = time.Now().UTC()

	return nil
}

// Close permanently closes the wallet. The ledger balance must be zero.
func (w *Wallet) Close(reason string) error {
	if w.status == vo.WalletClosed {
		return errors.New("wallet is already closed")
	}
	if !w.ledgerBalance.IsZero() {
		return fmt.Errorf("cannot close wallet with non-zero balance: %s", w.ledgerBalance)
	}

	now := time.Now().UTC()
	w.status = vo.WalletClosed
	w.closedAt = &now
	w.closeReason = reason
	w.updatedAt = now

	w.RaiseEvent(types.NewWalletClosedEvent(
		w.ID(),
		reason,
	))

	return nil
}

// UpdateCaps refreshes the cached KYC-driven caps after a tier upgrade.
func (w *Wallet) UpdateCaps(balanceCap, dailyCap *vo.Money) {
	w.currentBalanceCap = balanceCap
	w.currentDailyCap = dailyCap
	w.updatedAt = time.Now().UTC()
}

// LoadChildren is called by the repository during reconstitution.
func (w *Wallet) LoadChildren(
	vas []entities.VirtualAccount,
	holds []entities.WalletHold,
	goals []entities.SavingsGoal,
	txns []entities.WalletTransaction,
	accruals []entities.InterestAccrual,
) {
	w.virtualAccounts = vas
	w.holds = holds
	w.savingsGoals = goals
	w.transactions = txns
	w.accruals = accruals
}

func (w *Wallet) RestoreFreezeState(frozenAt time.Time, reason string) {
	w.frozenAt = &frozenAt
	w.frozenReason = reason
}

// RestoreCloseState rehydrates closed_at / close_reason from the DB row.
func (w *Wallet) RestoreCloseState(closedAt time.Time, reason string) {
	w.closedAt = &closedAt
	w.closeReason = reason
}
 
// RestoreLastTxnAt rehydrates last_txn_at from the DB row.
func (w *Wallet) RestoreLastTxnAt(t time.Time) {
	w.lastTxnAt = &t
}
 
// RestorePushNotifications rehydrates push_notifications from the DB row.
func (w *Wallet) RestorePushNotifications(enabled bool) {
	w.pushNotifications = enabled
}

func (w *Wallet) CreatedAt() time.Time { return w.createdAt }
 
// UpdatedAt returns the instant of the last write.
func (w *Wallet) UpdatedAt() time.Time { return w.updatedAt }