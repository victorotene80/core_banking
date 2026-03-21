package valueobjects

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type JournalRef string

// NewJournalRef generates a human-readable journal reference.
// Format: JNL{YYYYMMDD}{8 random hex chars} — e.g. JNL202401151A2B3C4D
func NewJournalRef() JournalRef {
	return JournalRef(fmt.Sprintf(
		"JNL%s%s",
		time.Now().UTC().Format("20060102"),
		strings.ToUpper(uuid.NewString()[:8]),
	))
}

func (j JournalRef) String() string { return string(j) }
