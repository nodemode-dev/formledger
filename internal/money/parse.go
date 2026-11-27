package money

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

var (
	ErrEmpty           = errors.New("money: the amount is empty")
	ErrUnknownCurrency = errors.New("money: unknown currency")
	ErrSyntax          = errors.New("money: the amount is not a plain decimal number")
	ErrPrecision       = errors.New("money: too many decimal places for the currency")
	ErrOverflow        = errors.New("money: the amount is too large")
)

func Parse(s, code string) (int64, error) {
	digits, ok := Exponent(code)
	if !ok {
		return 0, fmt.Errorf("%w %q", ErrUnknownCurrency, code)
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrEmpty
	}
	neg := false
	switch s[0] {
	case '-':
		neg = true
		s = s[1:]
	case '+':
		s = s[1:]
	}
	whole, frac, hasPoint := strings.Cut(s, ".")
	if whole == "" && frac == "" {
		return 0, fmt.Errorf("%w: %q", ErrSyntax, s)
	}
	if hasPoint && frac == "" {
		return 0, fmt.Errorf("%w: nothing after the decimal point", ErrSyntax)
	}
	if !allDigits(whole) || !allDigits(frac) {
		return 0, fmt.Errorf("%w: only digits, one sign and one decimal point are allowed", ErrSyntax)
	}
	if len(frac) > digits {
		return 0, fmt.Errorf("%w: %s allows %d, got %d", ErrPrecision, code, digits, len(frac))
	}
	frac += strings.Repeat("0", digits-len(frac))
	var limit uint64 = math.MaxInt64
	if neg {
		limit++
	}
	var n uint64
	for _, r := range whole + frac {
		d := uint64(r - '0')
		if n > (limit-d)/10 {
			return 0, ErrOverflow
		}
		n = n*10 + d
	}
	if neg {
		if n == limit {
			return math.MinInt64, nil
		}
		return -int64(n), nil
	}
	return int64(n), nil
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
