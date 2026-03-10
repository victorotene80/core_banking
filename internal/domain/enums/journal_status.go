package enums

type JournalStatus string

const (
	JournalDraft    JournalStatus = "draft"
	JournalPosted   JournalStatus = "posted"
	JournalReversed JournalStatus = "reversed"
)
