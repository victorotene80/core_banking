package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const JournalPostedEventName = "ledger.journal_posted"

type JournalPostedPayload struct {
	JournalID   string
	JournalRef  string
	SourceType  string
	TotalAmount float64
	Currency    string
}

func NewJournalPostedEvent(
	journalID string,
	journalRef string,
	sourceType string,
	totalAmount float64,
	currency string,
) events.DomainEvent {
	return events.NewEvent(
		JournalPostedEventName,
		journalID,
		JournalPostedPayload{
			JournalID:   journalID,
			JournalRef:  journalRef,
			SourceType:  sourceType,
			TotalAmount: totalAmount,
			Currency:    currency,
		},
		nil,
	)
}
