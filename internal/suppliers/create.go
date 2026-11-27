package suppliers

import (
	"context"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/store"
)

type NewSupplier struct {
	Code             string `json:"code"`
	Name             string `json:"name"`
	Email            string `json:"email,omitempty"`
	Phone            string `json:"phone,omitempty"`
	Address          string `json:"address,omitempty"`
	TaxID            string `json:"taxId,omitempty"`
	Currency         string `json:"currency,omitempty"`
	Payable          string `json:"payableAccount,omitempty"`
	PaymentTermsDays *int   `json:"paymentTermsDays,omitempty"`
}

func (s *Service) Create(ctx context.Context, q store.Querier, in NewSupplier) (Supplier, error) {
	var c Supplier
	var err error
	if c.Code, err = cleanCode(in.Code); err != nil {
		return Supplier{}, err
	}
	if c.Name, err = cleanName(in.Name); err != nil {
		return Supplier{}, err
	}
	if c.Email, err = cleanEmail(in.Email); err != nil {
		return Supplier{}, err
	}
	if c.Phone, err = cleanText("phone", in.Phone); err != nil {
		return Supplier{}, err
	}
	if c.Address, err = cleanText("address", in.Address); err != nil {
		return Supplier{}, err
	}
	if c.TaxID, err = cleanText("taxId", in.TaxID); err != nil {
		return Supplier{}, err
	}
	if c.Currency, err = cleanCurrency(in.Currency); err != nil {
		return Supplier{}, err
	}
	c.PaymentTermsDays = defaultTerms
	if in.PaymentTermsDays != nil {
		if c.PaymentTermsDays, err = cleanTerms(*in.PaymentTermsDays); err != nil {
			return Supplier{}, err
		}
	}
	if _, err := s.ByCode(ctx, q, c.Code); err == nil {
		return Supplier{}, httpx.Fail(http.StatusConflict, "code_taken", "a supplier with code "+c.Code+" already exists")
	}
	acct, err := s.payable(ctx, q, in.Payable, c.Currency)
	if err != nil {
		return Supplier{}, err
	}
	id, now := ids.New(), store.NowMS()
	_, err = q.ExecContext(ctx, `INSERT INTO suppliers (id, code, name, email, phone, address, tax_id, currency,
		payable_account_id, payment_terms_days, active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`,
		id, c.Code, c.Name, c.Email, c.Phone, c.Address, c.TaxID, c.Currency, acct.ID, c.PaymentTermsDays, now, now)
	if err != nil {
		return Supplier{}, err
	}
	return s.Get(ctx, q, id)
}
