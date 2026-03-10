package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const JournalReversedEventName = "ledger.journal_reversed"

type JournalReversedPayload struct {
	JournalID          string
	JournalRef         string
	ReversingJournalID string
}

func NewJournalReversedEvent(
	journalID string,
	journalRef string,
	reversingJournalID string,
) events.DomainEvent {
	return events.NewEvent(
		JournalReversedEventName,
		journalID,
		JournalReversedPayload{
			JournalID:          journalID,
			JournalRef:         journalRef,
			ReversingJournalID: reversingJournalID,
		},
		nil,
	)
}
