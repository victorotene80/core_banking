package persistence

import (
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/jackc/pgx/v5/pgtype"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

// The database stores monetary columns as NUMERIC(20,4) in *major units*
// (e.g. 1000.5000 for NGN 1,000.50).
//
// vo.Money stores value in *minor units* as int64
// (e.g. 100050 for NGN 1,000.50).
//
// Conversion rule:
//   DB major → minor : multiply by 100  (round to nearest, but NUMERIC(20,4)
//                       from our own writes is always an exact integer of minor
//                       units so rounding never fires in practice)
//   minor → DB major : divide by 100    (exact, since we always store minor * 100)

// MoneyToPgNumeric converts a Money value to pgtype.Numeric for DB writes.
// The value written is major units with 4 decimal places, e.g. 1000.5000.
func MoneyToPgNumeric(m vo.Money) pgtype.Numeric {
	// minor units as a big.Int, then shift right by 2 decimal places so the
	// exponent stored is -2 (i.e. value = int * 10^-2 = major units).
	n := pgtype.Numeric{
		Int:   big.NewInt(m.MinorUnits()),
		Exp:   -2, // minor / 10^2 = major
		Valid: true,
	}
	return n
}

// NullableMoneyToPgNumeric converts *Money to pgtype.Numeric.
// A nil pointer becomes a NULL numeric (Valid: false).
func NullableMoneyToPgNumeric(m *vo.Money) pgtype.Numeric {
	if m == nil {
		return pgtype.Numeric{Valid: false}
	}
	return MoneyToPgNumeric(*m)
}

// PgNumericToMoney converts a pgtype.Numeric DB value to vo.Money.
// The numeric is assumed to be in major units (as written by MoneyToPgNumeric).
// Returns an error if the numeric is NULL (use PgNullableNumericToMoney for
// nullable columns).
func PgNumericToMoney(n pgtype.Numeric, currency vo.CurrencyCode) (vo.Money, error) {
	if !n.Valid {
		return vo.Money{}, fmt.Errorf("PgNumericToMoney: unexpected NULL for non-nullable column (currency %s)", currency)
	}
	return numericToMoney(n, currency)
}

// PgNullableNumericToMoney converts a pgtype.Numeric to *vo.Money.
// Returns nil (no error) when the column is NULL.
func PgNullableNumericToMoney(n pgtype.Numeric, currency vo.CurrencyCode) (*vo.Money, error) {
	if !n.Valid {
		return nil, nil
	}
	m, err := numericToMoney(n, currency)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Internal
// ─────────────────────────────────────────────────────────────────────────────

// numericToMoney does the actual conversion from a valid pgtype.Numeric
// (major units) to vo.Money (minor units).
//
// pgtype.Numeric represents value = Int × 10^Exp.
// We need minor units = value × 100 = Int × 10^(Exp+2).
func numericToMoney(n pgtype.Numeric, currency vo.CurrencyCode) (vo.Money, error) {
	if n.NaN {
		return vo.Money{}, fmt.Errorf("numericToMoney: NaN is not a valid monetary value")
	}
	if n.InfinityModifier != pgtype.Finite {
		return vo.Money{}, fmt.Errorf("numericToMoney: infinite value is not a valid monetary value")
	}

	// Shift the exponent by +2 to convert major → minor.
	// Example: Int=100050, Exp=-4  →  minorShift = Exp+2 = -2
	//          minor = 100050 × 10^-2 = 1000.50  ← wrong, let's think again.
	//
	// Cleaner: compute as rational arithmetic then convert to int64.
	//
	// value (major) = Int × 10^Exp
	// minor = value × 100 = Int × 10^Exp × 10^2 = Int × 10^(Exp+2)
	//
	// If Exp+2 >= 0: minor = Int × 10^(Exp+2)   (scale up, no precision loss)
	// If Exp+2 <  0: minor = Int / 10^-(Exp+2)  (scale down, may truncate)

	if n.Int == nil {
		return vo.ZeroMoney(currency), nil
	}

	exp := int(n.Exp) + 2 // combined exponent after ×100

	intVal := new(big.Int).Set(n.Int)
	if exp >= 0 {
		// Scale up.
		factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(exp)), nil)
		intVal.Mul(intVal, factor)
	} else {
		// Scale down — divide and round half-up.
		divisor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-exp)), nil)
		remainder := new(big.Int)
		intVal.DivMod(intVal, divisor, remainder)

		// Round half-up: if remainder*2 >= divisor, add 1.
		doubleRem := new(big.Int).Mul(remainder, big.NewInt(2))
		if doubleRem.Cmp(divisor) >= 0 {
			intVal.Add(intVal, big.NewInt(1))
		}
	}

	if !intVal.IsInt64() {
		return vo.Money{}, fmt.Errorf(
			"numericToMoney: value overflows int64 for currency %s", currency,
		)
	}

	return vo.NewMoneyFromMinor(intVal.Int64(), currency)
}

func PgNumericToFloat64(n pgtype.Numeric) (float64, error) {
	if !n.Valid {
		return 0, nil
	}
	f, err := n.Float64Value()
	if err != nil {
		return 0, fmt.Errorf("pgNumericToFloat64: %w", err)
	}
	if !f.Valid {
		return 0, nil
	}
	return f.Float64, nil
}

func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func unmarshalJSONB(b []byte) (map[string]any, error) {
	if len(b) == 0 {
		return nil, nil
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("unmarshalJSONB: %w", err)
	}
	return m, nil
}
