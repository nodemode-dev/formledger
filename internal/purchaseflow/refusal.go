package purchaseflow

import (
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

const (
	CodeWrongKind        = "wrong_kind"
	CodeNotDraft         = "not_draft"
	CodeNoLines          = "no_lines"
	CodeSupplierInactive = "supplier_inactive"
	CodeCurrencyMismatch = "currency_mismatch"
	CodeTotalsMismatch   = "totals_mismatch"
	CodeNoFiscalYear     = "no_fiscal_year"
	CodeNotConfirmed     = "not_confirmed"
	CodeNotPosted        = "not_posted"
	CodeAlreadyCancelled = "already_cancelled"
	CodeHasReceipt       = "has_receipt"
	CodeHasInvoice       = "has_invoice"
	CodeIsDraft          = "is_draft"
	CodeAlreadyAmended   = "already_amended"
	CodeAmendedDependent = "amended_has_dependent"
	CodeNoWarehouse      = "no_warehouse"
	CodeWarehouseNeeded  = "warehouse_required"
	CodeNoGRNIAccount    = "no_grni_account"
	CodeNegativeStock    = "negative_stock"
)

const (
	PrefixOrder   = "PO"
	PrefixReceipt = "GR"
	SourceReceipt = "goods_receipt"
	GRNISetting   = "purchasing.grni_account"
	GRNIDefault   = "2140"
	AllowNegative = "stock.allow_negative"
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
