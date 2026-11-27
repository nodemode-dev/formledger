package money

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

var ErrNotInteger = errors.New("money: minor must be a JSON integer")

func (a Amount) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(`{"minor":`)
	b.WriteString(strconv.FormatInt(a.Minor, 10))
	b.WriteString(`,"currency":`)
	code, _ := json.Marshal(a.Currency)
	b.Write(code)
	b.WriteByte('}')
	return b.Bytes(), nil
}

func (a *Amount) UnmarshalJSON(data []byte) error {
	var raw struct {
		Minor    *json.RawMessage `json:"minor"`
		Currency *string          `json:"currency"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("money: an amount is an object with minor and currency: %w", err)
	}
	if raw.Minor == nil {
		return errors.New("money: the amount has no minor")
	}
	if raw.Currency == nil {
		return errors.New("money: the amount has no currency")
	}
	n, err := MinorFromJSON(*raw.Minor)
	if err != nil {
		return err
	}
	if !Known(*raw.Currency) {
		return fmt.Errorf("%w %q", ErrUnknownCurrency, *raw.Currency)
	}
	*a = Amount{Minor: n, Currency: *raw.Currency}
	return nil
}

func MinorFromJSON(raw []byte) (int64, error) {
	s := string(bytes.TrimSpace(raw))
	if s == "" || s == "null" {
		return 0, fmt.Errorf("%w, got nothing", ErrNotInteger)
	}
	body := s
	if body[0] == '-' {
		body = body[1:]
	}
	if body == "" || !allDigits(body) {
		return 0, fmt.Errorf("%w, got %s", ErrNotInteger, s)
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, ErrOverflow
	}
	return n, nil
}
