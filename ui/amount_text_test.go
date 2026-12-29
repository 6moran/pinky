package ui

import "testing"

// A cost under a dollar shows three decimals, but one that rounds to a
// whole dollar at three decimals read "US$1.000": it is US$1.00, as a cost
// of exactly 1 is.
func TestAmountTextDollarsUnderOneThatRoundToOne(t *testing.T) {
	tests := []struct {
		cost float64
		want string
	}{
		{0.9996, "48,210 tokens · US$1.00"},
		{0.9995, "48,210 tokens · US$1.00"},
		{0.9994, "48,210 tokens · US$0.999"},
		{0.9951, "48,210 tokens · US$0.995"},
		{1, "48,210 tokens · US$1.00"},
		{12.345, "48,210 tokens · US$12.35"},
	}
	for _, tt := range tests {
		if got := amountText(48210, tt.cost, 0); got != tt.want {
			t.Errorf("amountText(48210, %v, 0) = %q, want %q", tt.cost, got, tt.want)
		}
	}
}
