package utils

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// FormatMoney formats a monetary value using a thousand separator, two
// decimals and the currency suffix, e.g. "25.500,00 Kz".
func FormatMoney(v float64, currency string) string {
	return formatNum(v, 2) + " " + currency
}

// FormatMoneyCompact formats a monetary value without decimals,
// e.g. "25.500 Kz".
func FormatMoneyCompact(v float64, currency string) string {
	return formatNum(v, 0) + " " + currency
}

// FormatInt renders an integer with thousand separators.
func FormatInt(n int64) string {
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	runes := []rune(s)
	var out []rune
	for i, r := range runes {
		if i > 0 && (len(runes)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, r)
	}
	return sign + string(out)
}

func formatNum(v float64, decimals int) string {
	s := fixed(v, decimals)
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign = "-"
		s = strings.TrimPrefix(s, "-")
	}

	intPart := s
	fracPart := ""
	if i := strings.IndexByte(s, ','); i >= 0 {
		intPart = s[:i]
		fracPart = s[i:]
	}

	runes := []rune(intPart)
	var out []rune
	for i, r := range runes {
		if i > 0 && (len(runes)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, r)
	}
	return sign + string(out) + fracPart
}

// fixed renders v with exactly `decimals` digits, using decimal comma.
func fixed(v float64, decimals int) string {
	mult := math.Pow(10, float64(decimals))
	r := math.Round(v * mult)
	// Remove the trailing ".0" from integer-like floats.
	n := int64(r)
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	if decimals > 0 {
		pad := decimals - len(s)
		if pad > 0 {
			s = strings.Repeat("0", pad) + s
		}
		if decimals == 2 {
			return sign + s[:len(s)-2] + "," + s[len(s)-2:]
		}
		return sign + s[:len(s)-decimals] + "," + s[len(s)-decimals:]
	}
	return sign + s
}

// FormatDate renders a date as dd/mm/yyyy.
func FormatDate(t time.Time) string {
	return t.Format("02/01/2006")
}

// FormatDateTime renders a date and time as dd/mm/yyyy hh:mm.
func FormatDateTime(t time.Time) string {
	return t.Format("02/01/2006 15:04")
}
