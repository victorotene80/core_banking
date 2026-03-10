package valueobjects

import (
	"fmt"

	"github.com/victorotene80/core_banking/internal/domain"
)

type PercentageShare struct {
	value float64 // 0 < v ≤ 100
}

func NewPercentageShare(v float64) (PercentageShare, error) {
	if v <= 0 || v > 100 {
		return PercentageShare{}, domain.ErrInvalidPercentage
	}
	return PercentageShare{value: v}, nil
}

func (p PercentageShare) Value() float64 { return p.value }
func (p PercentageShare) String() string { return fmt.Sprintf("%.2f%%", p.value) }
