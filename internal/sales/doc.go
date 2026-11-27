package sales

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

const (
	Quote   = "quote"
	Order   = "order"
	Invoice = "invoice"

	Draft     = "draft"
	Posted    = "posted"
	Cancelled = "cancelled"

	maxLines = 500
	maxMemo  = 1000
	maxDesc  = 1000
)

type Line struct {
	ID              string `json:"id"`
	LineNo          int    `json:"lineNo"`
	ItemID          string `json:"itemId"`
	Item            string `json:"item"`
	Description     string `json:"description"`
	QuantityMilli   int64  `json:"quantityMilli"`
	UnitPrice       int64  `json:"unitPrice"`
	TaxRateID       string `json:"taxRateId"`
	TaxRate         string `json:"taxRate"`
	RateBP          int64  `json:"rateBp"`
	IncomeAccountID string `json:"incomeAccountId"`
	IncomeAccount   string `json:"incomeAccount"`
	LineSubtotal    int64  `json:"lineSubtotal"`
	LineTax         int64  `json:"lineTax"`
	LineTotal       int64  `json:"lineTotal"`
}

type Doc struct {
	ID             string `json:"id"`
	Kind           string `json:"kind"`
	Number         string `json:"number"`
	Date           string `json:"date"`
	DueDate        string `json:"dueDate"`
	CustomerID     string `json:"customerId"`
	Customer       string `json:"customer"`
	CustomerName   string `json:"customerName"`
	Currency       string `json:"currency"`
	Status         string `json:"status"`
	SourceID       string `json:"sourceId"`
	AmendsID       string `json:"amendsId"`
	Subtotal       int64  `json:"subtotal"`
	TaxTotal       int64  `json:"taxTotal"`
	Total          int64  `json:"total"`
	JournalEntryID string `json:"journalEntryId"`
	Memo           string `json:"memo"`
	CreatedBy      string `json:"createdBy"`
	CreatedAt      int64  `json:"createdAt"`
	PostedBy       string `json:"postedBy"`
	PostedAt       int64  `json:"postedAt"`
	CancelledBy    string `json:"cancelledBy"`
	CancelledAt    int64  `json:"cancelledAt"`
	LineCount      int    `json:"lineCount"`
	Lines          []Line `json:"lines,omitempty"`
}

type LineInput struct {
	Item          string          `json:"item"`
	Description   *string         `json:"description"`
	QuantityMilli json.RawMessage `json:"quantityMilli"`
	UnitPrice     json.RawMessage `json:"unitPrice"`
	TaxRate       *string         `json:"taxRate"`
	IncomeAccount string          `json:"incomeAccount"`
}

type DraftInput struct {
	Kind     *string      `json:"kind"`
	Date     *string      `json:"date"`
	DueDate  *string      `json:"dueDate"`
	Customer *string      `json:"customer"`
	Memo     *string      `json:"memo"`
	Lines    *[]LineInput `json:"lines"`
}

func bad(code, msg string) *httpx.APIError {
	return httpx.Fail(http.StatusBadRequest, code, msg)
}

func refuse(code, msg string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, msg)
}

func ValidKind(k string) bool { return k == Quote || k == Order || k == Invoice }

func wholeNumber(raw json.RawMessage, field string) (int64, bool, error) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return 0, false, nil
	}
	if strings.HasPrefix(s, "\"") {
		return 0, false, bad("bad_number", field+" must be a JSON integer, not text")
	}
	if strings.ContainsAny(s, ".eE") {
		return 0, false, bad("bad_number", field+" must be a whole JSON integer, not a decimal")
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		var ne *strconv.NumError
		if errors.As(err, &ne) && errors.Is(ne.Err, strconv.ErrRange) {
			return 0, false, bad("bad_number", field+" is too large")
		}
		return 0, false, bad("bad_number", field+" must be a JSON integer")
	}
	if n < 0 {
		return 0, false, bad("bad_number", field+" must not be negative")
	}
	return n, true, nil
}
