package valueobjects

type GoalStatus string

const (
	GoalActive    GoalStatus = "active"
	GoalPaused    GoalStatus = "paused"
	GoalCompleted GoalStatus = "completed"
	GoalBroken    GoalStatus = "broken"
	GoalCancelled GoalStatus = "cancelled"
)

func (g GoalStatus) IsOpen() bool { return g == GoalActive || g == GoalPaused }
