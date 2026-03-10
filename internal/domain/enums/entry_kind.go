package enums

type EntryKind string

const (
	EntryDeposit            EntryKind = "deposit"
	EntryWithdrawal         EntryKind = "withdrawal"
	EntryTransfer           EntryKind = "transfer"
	EntryFee                EntryKind = "fee"
	EntryInterest           EntryKind = "interest"
	EntryReversal           EntryKind = "reversal"
	EntryGoalLock           EntryKind = "goal_lock"
	EntryGoalRelease        EntryKind = "goal_release"
	EntryAdjustment         EntryKind = "adjustment"
	EntryProviderSettlement EntryKind = "provider_settlement"
	EntryCashback           EntryKind = "cashback"
	EntryReferralBonus      EntryKind = "referral_bonus"
)