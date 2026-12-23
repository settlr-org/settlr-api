package httpx

import "testing"

func TestMoneyText(t *testing.T) {
	cases := map[int64]string{
		0:         "NPR 0.00",
		5:         "NPR 0.05",
		160000:    "NPR 1,600.00",
		123456789: "NPR 1,234,567.89",
		-250000:   "NPR -2,500.00",
		100000000: "NPR 1,000,000.00",
	}
	for minor, want := range cases {
		if got := MoneyText(minor, "NPR"); got != want {
			t.Errorf("MoneyText(%d) = %q, want %q", minor, got, want)
		}
	}
}
