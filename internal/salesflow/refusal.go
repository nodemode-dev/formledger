package salesflow

import (
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

const (
	CodeWrongKind        = "wrong_kind"
	CodeNotDraft         = "not_draft"
	CodeNoLines          = "no_lines"
	CodeCustomerInactive = "customer_inactive"
	CodeCurrencyMismatch = "currency_mismatch"
	CodeTotalsMismatch   = "totals_mismatch"
	CodeNoFiscalYear     = "no_fiscal_year"
	CodeNotConfirmed     = "not_confirmed"
	CodeAlreadyCancelled = "already_cancelled"
	CodeHasOrder         = "has_order"
	CodeHasInvoice       = "has_invoice"
	CodeHasDelivery      = "has_delivery"
	CodeIsDraft          = "is_draft"
	CodeAlreadyAmended   = "already_amended"
	CodeAmendedDependent = "amended_has_dependent"
)

func refuse(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
}

func IsRefusal(err error) (*httpx.APIError, bool) {
	var api *httpx.APIError
	if errors.As(err, &api) && api.Status == http.StatusUnprocessableEntity {
		return api, true
	}
	return nil, false
}
