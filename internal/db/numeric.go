package db

import (
	"math/big"

	"github.com/jackc/pgx/v5/pgtype"
)

// NumericToInt converts a NUMERIC column to an int, truncating any fraction.
// An invalid (NULL or unconvertible) value yields 0.
func NumericToInt(n pgtype.Numeric) int {
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}

	return int(f.Float64)
}

// IntToNumeric converts an int to a valid NUMERIC value.
func IntToNumeric(v int) pgtype.Numeric {
	return pgtype.Numeric{Int: big.NewInt(int64(v)), Valid: true}
}
