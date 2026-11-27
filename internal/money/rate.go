package money

import (
	"errors"
	"math/bits"
)

type Rounding int

const (
	HalfEven Rounding = iota
	HalfUp
)

var ErrRate = errors.New("money: the rate denominator must be positive")

func MulRate(minor int64, numerator, denominator int64, mode Rounding) (int64, error) {
	if denominator <= 0 {
		return 0, ErrRate
	}
	if mode != HalfEven && mode != HalfUp {
		return 0, errors.New("money: unknown rounding mode")
	}
	neg := (minor < 0) != (numerator < 0)
	hi, lo := bits.Mul64(magnitude(minor), magnitude(numerator))
	den := uint64(denominator)
	if hi >= den {
		return 0, ErrOverflow
	}
	q, r := bits.Div64(hi, lo, den)
	twice := 2 * r
	if twice > den || (twice == den && (mode == HalfUp || q%2 == 1)) {
		q++
	}
	if q == 0 {
		return 0, nil
	}
	if neg {
		if q > 1<<63 {
			return 0, ErrOverflow
		}
		return -int64(q-1) - 1, nil
	}
	if q > 1<<63-1 {
		return 0, ErrOverflow
	}
	return int64(q), nil
}

func (a Amount) MulRate(numerator, denominator int64, mode Rounding) (Amount, error) {
	n, err := MulRate(a.Minor, numerator, denominator, mode)
	if err != nil {
		return Amount{}, err
	}
	return Amount{Minor: n, Currency: a.Currency}, nil
}

func magnitude(n int64) uint64 {
	if n < 0 {
		return uint64(-(n + 1)) + 1
	}
	return uint64(n)
}
