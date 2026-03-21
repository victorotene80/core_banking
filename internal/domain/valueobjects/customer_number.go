package valueobjects

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type CustomerNumber string

func NewCustomerNumber() CustomerNumber {
	return CustomerNumber(fmt.Sprintf(
		"NBK%s%s",
		time.Now().UTC().Format("20060102"),
		strings.ToUpper(uuid.NewString()[:8]),
	))
}

func (c CustomerNumber) String() string { return string(c) }
