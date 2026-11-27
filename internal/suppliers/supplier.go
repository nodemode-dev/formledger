package suppliers

import (
	"net/http"
	"net/mail"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	maxCode      = 20
	maxName      = 120
	maxField     = 500
	maxTerms     = 365
	defaultTerms = 30
)

const defaultPayableCode = "2110"

type Supplier struct {
	ID               string `json:"id"`
	Code             string `json:"code"`
	Name             string `json:"name"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	Address          string `json:"address"`
	TaxID            string `json:"taxId"`
	Currency         string `json:"currency"`
	PayableID        string `json:"payableAccountId"`
	PayableCode      string `json:"payableAccount"`
	PaymentTermsDays int    `json:"paymentTermsDays"`
	Active           bool   `json:"active"`
	CreatedAt        int64  `json:"createdAt"`
	UpdatedAt        int64  `json:"updatedAt"`
}

type Service struct {
	st *store.Store
}

func New(st *store.Store) *Service { return &Service{st: st} }

func invalid(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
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

func cleanCurrency(c string) (string, error) {
	c = strings.ToUpper(strings.TrimSpace(c))
	if c == "" {
		return money.DefaultCurrency, nil
	}
	if !money.Known(c) {
		return "", invalid("bad_currency", "unknown currency "+c)
	}
	return c, nil
}

func cleanTerms(n int) (int, error) {
	if n < 0 || n > maxTerms {
		return 0, invalid("bad_terms", "payment terms must be 0 to 365 days")
	}
	return n, nil
}

func cleanText(field, v string) (string, error) {
	v = strings.TrimSpace(v)
	if len([]rune(v)) > maxField {
		return "", invalid("bad_"+field, field+" must be at most 500 characters")
	}
	return v, nil
}

func cleanEmail(v string) (string, error) {
	v, err := cleanText("email", v)
	if err != nil || v == "" {
		return v, err
	}
	a, perr := mail.ParseAddress(v)
	if perr != nil || a.Address != v {
		return "", invalid("bad_email", "email must be a plain address such as name@example.com")
	}
	return v, nil
}
