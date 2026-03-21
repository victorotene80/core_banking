package enums

type IntlTransferStatus string

const (
    IntlTransferSourceJournaled    IntlTransferStatus = "source_journaled"
    IntlTransferDisbursementQueued IntlTransferStatus = "disbursement_queued"
    IntlTransferDisbursed          IntlTransferStatus = "disbursed"
    IntlTransferFailed             IntlTransferStatus = "failed"
    IntlTransferReversed           IntlTransferStatus = "reversed"
)