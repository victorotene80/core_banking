package enums

type ScreeningAction string

const (
	ActionNone           ScreeningAction = "none"
	ActionRecordAttached ScreeningAction = "record_attached"
	ActionCaseOpened     ScreeningAction = "case_opened"
	ActionRiskElevated   ScreeningAction = "risk_elevated"
	ActionSanctioned     ScreeningAction = "sanctioned"
)
