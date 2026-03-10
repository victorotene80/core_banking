package enums

type HoldType string

const (
	HoldTransfer HoldType = "transfer"
	HoldCardAuth HoldType = "card_auth"
	HoldAdmin    HoldType = "admin"
	HoldGoalLock HoldType = "goal_lock"
)