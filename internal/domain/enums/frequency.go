package enums

type Frequency string

const (
	FreqOneTime      Frequency = "one_time"
	FreqDaily        Frequency = "daily"
	FreqWeekly       Frequency = "weekly"
	FreqBiWeekly     Frequency = "bi_weekly"
	FreqMonthly      Frequency = "monthly"
	FreqQuarterly    Frequency = "quarterly"
	FreqSemiAnnually Frequency = "semi_annually"
	FreqAnnually     Frequency = "annually"
)