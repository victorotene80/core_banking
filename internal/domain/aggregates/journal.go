package aggregates

import (
	"errors"
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	types "github.com/victorotene80/core_banking/internal/domain/events/types"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type Journal struct {
	*AggregateRoot

	journalRef  vo.JournalRef
	description string
	sourceType  string
	sourceID    *string

	currency    vo.CurrencyCode
	totalDebit  vo.Money
	totalCredit vo.Money
	valueDate   time.Time

	status   enums.JournalStatus
	postedAt *time.Time
	postedBy *string

	reversedByJournalID *string

	entries []entities.JournalEntry

	createdBy *string
	createdAt time.Time
	updatedAt time.Time
}

func NewJournalAggregate(
	id string,
	ref vo.JournalRef,
	description, sourceType string,
	sourceID *string,
	currency vo.CurrencyCode,
	valueDate time.Time,
	createdBy *string,
) *Journal {
	now := time.Now().UTC()
	zero := vo.ZeroMoney(currency)

	return &Journal{
		AggregateRoot: NewAggregateRoot(id, 0),
		journalRef:    ref,
		description:   description,
		sourceType:    sourceType,
		sourceID:      sourceID,
		currency:      currency,
		totalDebit:    zero,
		totalCredit:   zero,
		valueDate:     valueDate,
		status:        enums.JournalDraft,
		createdBy:     createdBy,
		createdAt:     now,
		updatedAt:     now,
	}
}

func ReconstituteJournalAggregate(
	id string,
	version int,
	ref vo.JournalRef,
	description, sourceType string,
	currency vo.CurrencyCode,
	debit, credit vo.Money,
	status enums.JournalStatus,
	createdAt, updatedAt time.Time,
) *Journal {
	return &Journal{
		AggregateRoot: NewAggregateRoot(id, version),
		journalRef:    ref,
		description:   description,
		sourceType:    sourceType,
		currency:      currency,
		totalDebit:    debit,
		totalCredit:   credit,
		status:        status,
		createdAt:     createdAt,
		updatedAt:     updatedAt,
	}
}

func (j *Journal) JournalRef() vo.JournalRef  { return j.journalRef }
func (j *Journal) Description() string        { return j.description }
func (j *Journal) SourceType() string         { return j.sourceType }
func (j *Journal) SourceID() *string          { return j.sourceID }
func (j *Journal) Currency() vo.CurrencyCode  { return j.currency }
func (j *Journal) TotalDebit() vo.Money       { return j.totalDebit }
func (j *Journal) TotalCredit() vo.Money      { return j.totalCredit }
func (j *Journal) ValueDate() time.Time       { return j.valueDate }
func (j *Journal) Status() enums.JournalStatus   { return j.status }
func (j *Journal) PostedAt() *time.Time       { return j.postedAt }
func (j *Journal) PostedBy() *string          { return j.postedBy }
func (j *Journal) Entries() []entities.JournalEntry { return j.entries }
func (j *Journal) IsDraft() bool              { return j.status == enums.JournalDraft }
func (j *Journal) IsPosted() bool             { return j.status == enums.JournalPosted }
func (j *Journal) IsReversed() bool           { return j.status == enums.JournalReversed }

func (j *Journal) AddEntry(entry entities.JournalEntry) error {
	if !j.IsDraft() {
		return fmt.Errorf("cannot add entries to a %s journal", j.status)
	}

	var err error
	if entry.DC() == enums.Debit {
		j.totalDebit, err = j.totalDebit.Add(entry.Amount())
	} else {
		j.totalCredit, err = j.totalCredit.Add(entry.Amount())
	}
	if err != nil {
		return err
	}

	j.entries = append(j.entries, entry)
	j.updatedAt = time.Now().UTC()
	return nil
}

func (j *Journal) Post(postedBy *string) error {
	if !j.IsDraft() {
		return fmt.Errorf("only a draft journal can be posted; current status: %s", j.status)
	}
	if len(j.entries) == 0 {
		return errors.New("cannot post a journal with no entries")
	}
	if !j.totalDebit.Equals(j.totalCredit) {
		return fmt.Errorf(
			"journal %s is unbalanced: debits=%s, credits=%s",
			j.journalRef,
			j.totalDebit,
			j.totalCredit,
		)
	}

	now := time.Now().UTC()
	j.status = enums.JournalPosted
	j.postedAt = &now
	j.postedBy = postedBy
	j.updatedAt = now

	j.RaiseEvent(types.NewJournalPostedEvent(
		j.ID(),
		string(j.journalRef),
		j.sourceType,
		j.totalDebit.MajorUnits(),
		string(j.currency),
	))

	return nil
}

func (j *Journal) Reverse(reversingJournalID string) error {
	if !j.IsPosted() {
		return fmt.Errorf("only a posted journal can be reversed; current: %s", j.status)
	}
	if j.IsReversed() {
		return errors.New("journal has already been reversed")
	}

	j.status = enums.JournalReversed
	j.reversedByJournalID = &reversingJournalID
	j.updatedAt = time.Now().UTC()

	j.RaiseEvent(types.NewJournalReversedEvent(
		j.ID(),
		string(j.journalRef),
		reversingJournalID,
	))

	return nil
}

func (j *Journal) LoadEntries(entries []entities.JournalEntry) {
	j.entries = entries
}

type GLAccountAggregate struct {
	*AggregateRoot
	account *entities.GLAccount
}

func NewGLAccountAggregate(id string, account *entities.GLAccount) *GLAccountAggregate {
	return &GLAccountAggregate{
		AggregateRoot: NewAggregateRoot(id, 0),
		account:       account,
	}
}

func (g *GLAccountAggregate) Account() *entities.GLAccount { return g.account }

func (g *GLAccountAggregate) ApplyPosting(dc enums.DC, amount vo.Money) error {
	return g.account.ApplyPosting(dc, amount)
}

func (g *GLAccountAggregate) Deactivate() error {
	if g.account.IsSystem() {
		return fmt.Errorf("GL %s is a system account and cannot be deactivated", g.account.GLCode())
	}
	return nil
}
