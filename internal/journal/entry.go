package journal

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/money"
)

const (
	Draft     = "draft"
	Posted    = "posted"
	Cancelled = "cancelled"

	maxLines = 500
	maxMemo  = 1000
)

type Line struct {
	ID        string `json:"id"`
	LineNo    int    `json:"lineNo"`
	AccountID string `json:"accountId"`
	Account   string `json:"account"`
	Debit     int64  `json:"debit"`
	Credit    int64  `json:"credit"`
	Memo      string `json:"memo"`
}

type Entry struct {
	ID           string `json:"id"`
	Number       string `json:"number"`
	Date         string `json:"date"`
	PeriodID     string `json:"periodId"`
	Memo         string `json:"memo"`
	Currency     string `json:"currency"`
	Status       string `json:"status"`
	ReversesID   string `json:"reversesId"`
	ReversedByID string `json:"reversedById"`
	CreatedBy    string `json:"createdBy"`
	CreatedAt    int64  `json:"createdAt"`
	PostedBy     string `json:"postedBy"`
	PostedAt     int64  `json:"postedAt"`
	TotalDebit   int64  `json:"totalDebit"`
	TotalCredit  int64  `json:"totalCredit"`
	LineCount    int    `json:"lineCount"`
	Lines        []Line `json:"lines,omitempty"`
}

type LineInput struct {
	Account string          `json:"account"`
	Debit   json.RawMessage `json:"debit"`
	Credit  json.RawMessage `json:"credit"`
	Memo    string          `json:"memo"`
}

type DraftInput struct {
	Date     *string      `json:"date"`
	Memo     *string      `json:"memo"`
	Currency *string      `json:"currency"`
	Lines    *[]LineInput `json:"lines"`
}

func bad(code, msg string) *httpx.APIError {
	return httpx.Fail(http.StatusBadRequest, code, msg)
}

func Amount(raw json.RawMessage, field string) (int64, error) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return 0, nil
	}
	if strings.HasPrefix(s, "\"") {
		return 0, bad("bad_amount", field+" must be a JSON integer of minor units, not text")
	}
	if strings.ContainsAny(s, ".eE") {
		return 0, bad("bad_amount", field+" must be a whole number of minor units, not a decimal")
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		var ne *strconv.NumError
		if errors.As(err, &ne) && errors.Is(ne.Err, strconv.ErrRange) {
			return 0, bad("bad_amount", field+" is too large")
		}
		return 0, bad("bad_amount", field+" must be a JSON integer of minor units")
	}
	if n < 0 {
		return 0, bad("bad_amount", field+" must not be negative")
	}
	return n, nil
}

func ValidDate(s string) bool {
	t, err := time.Parse(time.DateOnly, s)
	return err == nil && t.Format(time.DateOnly) == s
}

func Currency(s string) (string, error) {
	c := strings.ToUpper(strings.TrimSpace(s))
	if c == "" {
		return money.DefaultCurrency, nil
	}
	if _, ok := money.Exponent(c); !ok {
		return "", bad("bad_currency", "currency "+s+" is not one this ledger knows")
	}
	return c, nil
}
