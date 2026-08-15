package reporter

import (
	"math"
	"testing"
)

func TestCalculateDistinctN_BigramRatio(t *testing.T) {
	got := NewReportGenerator(nil).CalculateDistinctN([]string{"abab"}, 2)
	want := 2.0 / 3.0
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("CalculateDistinctN=%v, want %v", got, want)
	}
}
