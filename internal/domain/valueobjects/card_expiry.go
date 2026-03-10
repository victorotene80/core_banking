package valueobjects

import (
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain"
)

type CardExpiry struct {
	month int
	year  int
}

func NewCardExpiry(month, year int) (CardExpiry, error) {
	if month < 1 || month > 12 {
		return CardExpiry{}, domain.ErrInvalidCardExpiry
	}
	return CardExpiry{month: month, year: year}, nil
}

func (c CardExpiry) Month() int     { return c.month }
func (c CardExpiry) Year() int      { return c.year }
func (c CardExpiry) String() string { return fmt.Sprintf("%02d/%d", c.month, c.year) }

func (c CardExpiry) IsExpired() bool {
	now := time.Now().UTC()
	return c.year < now.Year() || (c.year == now.Year() && c.month < int(now.Month()))
}
