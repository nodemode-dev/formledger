package coa

import (
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	Asset     = "asset"
	Liability = "liability"
	Equity    = "equity"
	Income    = "income"
	Expense   = "expense"

	maxCode = 20
	maxName = 120
)

var Types = []string{Asset, Liability, Equity, Income, Expense}

type Account struct {
	ID         string `json:"id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	ParentID   string `json:"parentId"`
	ParentCode string `json:"parentCode"`
	IsGroup    bool   `json:"isGroup"`
	IsCash     bool   `json:"isCash"`
	Currency   string `json:"currency"`
	Active     bool   `json:"active"`
	CreatedAt  int64  `json:"createdAt"`
	UpdatedAt  int64  `json:"updatedAt"`
}

type Service struct {
	st *store.Store
}

func New(st *store.Store) *Service { return &Service{st: st} }

func invalid(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
}

func ValidType(t string) bool {
	for _, x := range Types {
		if x == t {
			return true
		}
	}
	return false
}

func cleanCode(code string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" || len(code) > maxCode {
		return "", invalid("bad_code", "code must be 1 to 20 characters")
	}
	for _, c := range code {
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '.' || c == '-') {
			return "", invalid("bad_code", "code may hold only letters, digits, dots and hyphens")
		}
	}
	return code, nil
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > maxName {
		return "", invalid("bad_name", "name must be 1 to 120 characters")
	}
	return name, nil
}

func checkCash(cash bool, typ string, group bool) error {
	if !cash {
		return nil
	}
	if typ != Asset {
		return invalid("bad_cash", "only an asset account can be a cash or bank account")
	}
	if group {
		return invalid("bad_cash", "a group account cannot be a cash or bank account; mark the accounts under it")
	}
	return nil
}

func cleanCurrency(c string) (string, error) {
	c = strings.ToUpper(strings.TrimSpace(c))
	if c == "" {
		return money.DefaultCurrency, nil
	}
	if _, ok := money.Exponent(c); !ok {
		return "", invalid("bad_currency", "unknown currency "+c)
	}
	return c, nil
}
