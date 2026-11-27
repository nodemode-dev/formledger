package printout

import (
	"encoding/json"
	"errors"
)

var ErrUnavailable = errors.New("renderer not available")

type Renderer interface {
	Render(d *Document) ([]byte, error)
}

var renderers = []Renderer{plain{}}

func Render(d *Document) ([]byte, error) {
	for _, r := range renderers {
		b, err := r.Render(d)
		if errors.Is(err, ErrUnavailable) {
			continue
		}
		return b, err
	}
	return nil, ErrUnavailable
}

type Line struct {
	Item          string `json:"item"`
	Description   string `json:"description"`
	QuantityMilli int64  `json:"quantityMilli"`
	UnitPrice     int64  `json:"unitPrice"`
	TaxRate       string `json:"taxRate"`
	LineSubtotal  int64  `json:"lineSubtotal"`
}

type Document struct {
	Company      string `json:"-"`
	Kind         string `json:"kind"`
	Side         string `json:"-"`
	Number       string `json:"number"`
	Date         string `json:"date"`
	DueDate      string `json:"dueDate"`
	Customer     string `json:"customer"`
	CustomerName string `json:"customerName"`
	Supplier     string `json:"supplier"`
	SupplierName string `json:"supplierName"`
	SupplierRef  string `json:"supplierRef"`
	Currency     string `json:"currency"`
	Status       string `json:"status"`
	Subtotal     int64  `json:"subtotal"`
	TaxTotal     int64  `json:"taxTotal"`
	Total        int64  `json:"total"`
	Memo         string `json:"memo"`
	CreatedAt    int64  `json:"createdAt"`
	PostedAt     int64  `json:"postedAt"`
	CancelledAt  int64  `json:"cancelledAt"`
	Lines        []Line `json:"lines"`
}

func Decode(raw []byte, side, company string) (*Document, error) {
	var d Document
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, err
	}
	d.Side, d.Company = side, company
	return &d, nil
}

func (d *Document) Title() string {
	t := map[string]string{"quote": "Quote", "order": "Sales order", "invoice": "Invoice"}
	if d.Side == "purchase" {
		t = map[string]string{"order": "Purchase order", "invoice": "Purchase invoice", "receipt": "Goods receipt"}
	}
	if s, ok := t[d.Kind]; ok {
		return s
	}
	return d.Kind
}

func (d *Document) Stamp() int64 {
	s := d.CreatedAt
	if d.PostedAt > s {
		s = d.PostedAt
	}
	if d.CancelledAt > s {
		s = d.CancelledAt
	}
	return s
}
