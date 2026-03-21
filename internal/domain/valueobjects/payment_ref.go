package valueobjects

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type PaymentRef string

// NewPaymentRef generates a human-readable payment reference.
// Format: PAY{YYYYMMDD}{8 random hex chars} — e.g. PAY202401151A2B3C4D
// The DB trigger only fires when payment_ref is NULL or empty, so this
// Go-generated value becomes the canonical reference.
func NewPaymentRef() PaymentRef {
	return PaymentRef(fmt.Sprintf(
		"PAY%s%s",
		time.Now().UTC().Format("20060102"),
		strings.ToUpper(uuid.NewString()[:8]),
	))
}

func (p PaymentRef) String() string { return string(p) }
