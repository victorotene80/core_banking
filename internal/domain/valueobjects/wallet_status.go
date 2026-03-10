package valueobjects

type WalletStatus string

const (
	WalletActive    WalletStatus = "active"
	WalletFrozen    WalletStatus = "frozen"
	WalletSuspended WalletStatus = "suspended"
	WalletClosed    WalletStatus = "closed"
)

func (w WalletStatus) CanDebit() bool { return w == WalletActive }


func (w WalletStatus) CanCredit() bool { return w == WalletActive || w == WalletFrozen }
