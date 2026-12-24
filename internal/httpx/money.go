package httpx

import (
	"strconv"
	"strings"
)

// MoneyText formats minor units the way every client renders amounts:
// currency code first, thousands separators, two decimals ("NPR 1,600.00").
func MoneyText(minor int64, currency string) string {
	sign := ""
	if minor < 0 {
		sign = "-"
		minor = -minor
	}
	whole := strconv.FormatInt(minor/100, 10)
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	cents := minor % 100
	return strings.TrimSpace(currency) + " " + sign + b.String() + "." + twoDigits(cents)
}

func twoDigits(n int64) string {
	if n < 10 {
		return "0" + strconv.FormatInt(n, 10)
	}
	return strconv.FormatInt(n, 10)
}
