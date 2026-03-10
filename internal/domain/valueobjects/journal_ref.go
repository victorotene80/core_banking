package valueobjects

type JournalRef string

func (j JournalRef) String() string { return string(j) }
