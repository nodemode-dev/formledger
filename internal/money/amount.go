package money

import (
	"errors"
	"fmt"
	"math"
)

var ErrCurrencyMismatch = errors.New("money: the amounts are in different currencies")

type Amount struct {
	Minor    int64  `json:"minor"`
	Currency string `json:"currency"`
}

func New(minor int64, code string) (Amount, error) {
	if !Known(code) {
		return Amount{}, fmt.Errorf("%w %q", ErrUnknownCurrency, code)
	}
	return Amount{Minor: minor, Currency: code}, nil
}

func ParseAmount(s, code string) (Amount, error) {
	n, err := Parse(s, code)
	if err != nil {
		return Amount{}, err
	}
	return Amount{Minor: n, Currency: code}, nil
}

func (a Amount) String() string {
	return Format(a.Minor, a.Currency) + " " + a.Currency
}

func (a Amount) IsZero() bool {
	return a.Minor == 0
}

func (a Amount) same(b Amount) error {
	if a.Currency != b.Currency {
		return fmt.Errorf("%w: %s and %s", ErrCurrencyMismatch, a.Currency, b.Currency)
	}
	return nil
}

func (a Amount) Add(b Amount) (Amount, error) {
	if err := a.same(b); err != nil {
		return Amount{}, err
	}
	n, err := AddMinor(a.Minor, b.Minor)
	if err != nil {
		return Amount{}, err
	}
	return Amount{Minor: n, Currency: a.Currency}, nil
}

func (a Amount) Sub(b Amount) (Amount, error) {
	if err := a.same(b); err != nil {
		return Amount{}, err
	}
	n, err := SubMinor(a.Minor, b.Minor)
	if err != nil {
		return Amount{}, err
	}
	return Amount{Minor: n, Currency: a.Currency}, nil
}

func (a Amount) Neg() (Amount, error) {
	if a.Minor == math.MinInt64 {
		return Amount{}, ErrOverflow
	}
	return Amount{Minor: -a.Minor, Currency: a.Currency}, nil
}

func (a Amount) Cmp(b Amount) (int, error) {
	if err := a.same(b); err != nil {
		return 0, err
	}
	switch {
	case a.Minor < b.Minor:
		return -1, nil
	case a.Minor > b.Minor:
		return 1, nil
	}
	return 0, nil
}

func Sum(code string, amounts ...Amount) (Amount, error) {
	total, err := New(0, code)
	if err != nil {
		return Amount{}, err
	}
	for _, a := range amounts {
		if total, err = total.Add(a); err != nil {
			return Amount{}, err
		}
	}
	return total, nil
}

func AddMinor(a, b int64) (int64, error) {
	s := a + b
	if (b > 0 && s < a) || (b < 0 && s > a) {
		return 0, ErrOverflow
	}
	return s, nil
}

func SubMinor(a, b int64) (int64, error) {
	s := a - b
	if (b > 0 && s > a) || (b < 0 && s < a) {
		return 0, ErrOverflow
	}
	return s, nil
}
