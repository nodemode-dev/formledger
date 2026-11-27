package suppliers

import (
	"context"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Patch struct {
	Name             *string `json:"name,omitempty"`
	Email            *string `json:"email,omitempty"`
	Phone            *string `json:"phone,omitempty"`
	Address          *string `json:"address,omitempty"`
	TaxID            *string `json:"taxId,omitempty"`
	Currency         *string `json:"currency,omitempty"`
	Payable          *string `json:"payableAccount,omitempty"`
	PaymentTermsDays *int    `json:"paymentTermsDays,omitempty"`
	Active           *bool   `json:"active,omitempty"`
}

func (p Patch) empty() bool {
	return p.Name == nil && p.Email == nil && p.Phone == nil && p.Address == nil && p.TaxID == nil &&
		p.Currency == nil && p.Payable == nil && p.PaymentTermsDays == nil && p.Active == nil
}

func (s *Service) Update(ctx context.Context, q store.Querier, id string, p Patch) (before, after Supplier, err error) {
	if before, err = s.Get(ctx, q, id); err != nil {
		return
	}
	if p.empty() {
		return before, before, invalid("empty_patch", "give at least one field to change")
	}
	c := before
	set := func(dst *string, v *string, clean func(string) (string, error)) {
		if err == nil && v != nil {
			*dst, err = clean(*v)
		}
	}
	set(&c.Name, p.Name, cleanName)
	set(&c.Email, p.Email, cleanEmail)
	set(&c.Phone, p.Phone, func(v string) (string, error) { return cleanText("phone", v) })
	set(&c.Address, p.Address, func(v string) (string, error) { return cleanText("address", v) })
	set(&c.TaxID, p.TaxID, func(v string) (string, error) { return cleanText("taxId", v) })
	set(&c.Currency, p.Currency, cleanCurrency)
	if err != nil {
		return
	}
	if p.PaymentTermsDays != nil {
		if c.PaymentTermsDays, err = cleanTerms(*p.PaymentTermsDays); err != nil {
			return
		}
	}
	if p.Active != nil {
		c.Active = *p.Active
	}
	if c.Currency != before.Currency || p.Payable != nil {
		var has bool
		if has, err = s.HasDocuments(ctx, q, id); err != nil {
			return
		}
		code := before.PayableCode
		if p.Payable != nil {
			code = *p.Payable
		}
		if has && (c.Currency != before.Currency || code != before.PayableCode) {
			err = httpx.Fail(http.StatusUnprocessableEntity, "supplier_has_documents",
				"the currency and payable account of "+before.Code+" cannot change once a document exists for it")
			return
		}
		var acct account
		if acct, err = s.accountByCode(ctx, q, code); err != nil {
			return
		}
		if acct.ID != before.PayableID || c.Currency != before.Currency {
			if err = checkPayable(acct, c.Currency); err != nil {
				return
			}
		}
		c.PayableID = acct.ID
	}
	_, err = q.ExecContext(ctx, `UPDATE suppliers SET name = ?, email = ?, phone = ?, address = ?, tax_id = ?, currency = ?,
		payable_account_id = ?, payment_terms_days = ?, active = ?, updated_at = ? WHERE id = ?`,
		c.Name, c.Email, c.Phone, c.Address, c.TaxID, c.Currency, c.PayableID, c.PaymentTermsDays, store.Bool(c.Active), store.NowMS(), id)
	if err != nil {
		return
	}
	after, err = s.Get(ctx, q, id)
	return
}

func Changes(before, after Supplier) map[string]any {
	out := map[string]any{}
	add := func(k string, a, b any) {
		if a != b {
			out[k] = [2]any{a, b}
		}
	}
	add("name", before.Name, after.Name)
	add("email", before.Email, after.Email)
	add("phone", before.Phone, after.Phone)
	add("address", before.Address, after.Address)
	add("taxId", before.TaxID, after.TaxID)
	add("currency", before.Currency, after.Currency)
	add("payableAccount", before.PayableCode, after.PayableCode)
	add("paymentTermsDays", before.PaymentTermsDays, after.PaymentTermsDays)
	add("active", before.Active, after.Active)
	return out
}
