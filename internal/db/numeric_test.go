package db

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestIntToNumeric_RoundTrips(t *testing.T) {
	for _, v := range []int{0, 1, 30, 1000} {
		if got := NumericToInt(IntToNumeric(v)); got != v {
			t.Errorf("NumericToInt(IntToNumeric(%d)) = %d", v, got)
		}
	}
}

func TestNumericToInt_InvalidIsZero(t *testing.T) {
	if got := NumericToInt(pgtype.Numeric{}); got != 0 {
		t.Errorf("NumericToInt(invalid) = %d, want 0", got)
	}
}

func TestNumericToInt_TruncatesFraction(t *testing.T) {
	var n pgtype.Numeric
	if err := n.Scan("2.5"); err != nil {
		t.Fatal(err)
	}

	if got := NumericToInt(n); got != 2 {
		t.Errorf("NumericToInt(2.5) = %d, want 2", got)
	}
}
