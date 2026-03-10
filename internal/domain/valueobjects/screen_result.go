package valueobjects

type ScreenResult string

const (
	ScreenClear         ScreenResult = "clear"
	ScreenMatch         ScreenResult = "match"
	ScreenPossibleMatch ScreenResult = "possible_match"
	ScreenWhitelisted   ScreenResult = "whitelisted"
)

func (s ScreenResult) RequiresReview() bool {
	return s == ScreenMatch || s == ScreenPossibleMatch
}