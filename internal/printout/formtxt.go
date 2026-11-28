package printout

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type formtxt struct{}

func (formtxt) Name() string { return "formtxt" }

func formtxtBase() string {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("FORMLEDGER_PRINT")), "plain") {
		return ""
	}
	port := strings.TrimSpace(os.Getenv("FORMTXT_ENGINE_PORT"))
	if port == "" {
		port = "8210"
	}
	return "http://127.0.0.1:" + port
}

func formtxtTemplate(kind string) string {
	return strings.TrimSpace(os.Getenv("FORMLEDGER_FORMTXT_TEMPLATE_" + strings.ToUpper(strings.ReplaceAll(kind, "-", "_"))))
}

func (f formtxt) Render(d *Document) ([]byte, error) {
	kind := d.Kind
	if d.Side == "purchase" {
		kind = "purchase-" + d.Kind
		if d.Kind == "receipt" {
			kind = "goods-receipt"
		}
	}
	head := map[string]any{
		"company": d.Company, "title": d.Title(), "number": d.Number, "date": d.Date, "dueDate": d.DueDate,
		"customer": d.Customer, "customerName": d.CustomerName, "supplier": d.Supplier, "supplierName": d.SupplierName, "supplierRef": d.SupplierRef,
		"currency": d.Currency, "status": d.Status, "memo": d.Memo,
		"subtotal": amount(d.Subtotal, d.Currency), "taxTotal": amount(d.TaxTotal, d.Currency), "total": amount(d.Total, d.Currency),
	}
	var rows []map[string]any
	for _, l := range d.Lines {
		r := map[string]any{"item": l.Item, "description": l.Description, "quantity": quantity(l.QuantityMilli),
			"unitPrice": amount(l.UnitPrice, d.Currency), "taxRate": l.TaxRate, "lineSubtotal": amount(l.LineSubtotal, d.Currency)}
		for k, v := range head {
			r[k] = v
		}
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		rows = append(rows, head)
	}
	return f.run(kind, PageSize(d.Currency), d.Title()+" "+d.Number, rows)
}

func (f formtxt) Statement(s *Statement) ([]byte, error) {
	head := map[string]any{
		"company": s.Company, "customer": s.Customer.Code, "customerName": s.Customer.Name, "currency": s.Currency,
		"from": s.From, "to": s.To, "opening": amount(s.Opening, s.Currency), "closing": amount(s.Closing, s.Currency),
	}
	var rows []map[string]any
	for _, l := range s.Lines {
		r := map[string]any{"lineDate": l.Date, "event": eventWords[l.Kind], "reference": l.Number,
			"debit": amount(l.Debit, s.Currency), "credit": amount(l.Credit, s.Currency), "balance": amount(l.Balance, s.Currency)}
		for k, v := range head {
			r[k] = v
		}
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		rows = append(rows, head)
	}
	return f.run("statement", PageSize(s.Currency), "Statement "+s.Customer.Code, rows)
}

func (formtxt) run(kind, size, title string, rows []map[string]any) ([]byte, error) {
	base, template := formtxtBase(), formtxtTemplate(kind)
	if base == "" {
		return nil, ErrUnavailable
	}
	if template == "" {
		found, err := findShipped(base, kind, size)
		if err != nil {
			return nil, err
		}
		template = found
	}
	dir, err := os.MkdirTemp("", "formledger-print-")
	if err != nil {
		return nil, ErrUnavailable
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "print.pdf")
	body, err := json.Marshal(map[string]any{
		"template": template, "data": map[string]any{"records": rows},
		"mode": "list", "format": "pdf", "out": out, "title": title,
	})
	if err != nil {
		return nil, ErrUnavailable
	}
	resp, err := (&http.Client{Timeout: 13 * time.Second}).Post(base+"/api/reports/run", "application/json", bytes.NewReader(body))
	if err != nil {
		var late interface{ Timeout() bool }
		if errors.As(err, &late) && late.Timeout() {
			return nil, refused{"FormTxt did not answer within 13 seconds, so FormLedger drew the plain page. If FormTxt is asking Allow outside agents?, answer it and print again."}
		}
		return nil, ErrUnavailable
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var why struct {
			Detail any `json:"detail"`
		}
		_ = json.Unmarshal(raw, &why)
		detail, _ := why.Detail.(string)
		switch resp.StatusCode {
		case http.StatusForbidden:
			return nil, refused{"FormTxt refused to draw the page, so FormLedger drew the plain page. FormTxt said: " + strings.TrimSpace(detail) + " Open FormTxt, allow outside agents when it asks, or turn on Allow outside agents in its Preferences under Privacy, then print again."}
		case http.StatusNotFound:
			return nil, refused{"FormTxt has no template " + template + " for " + kind + ". Set FORMLEDGER_FORMTXT_TEMPLATE_" + strings.ToUpper(strings.ReplaceAll(kind, "-", "_")) + " to the id of a FormTxt document with merge fields."}
		}
		return nil, refused{"FormTxt could not draw the page (" + resp.Status + ": " + detail + "), so FormLedger drew the plain page."}
	}
	pdf, err := os.ReadFile(out)
	if err != nil || !bytes.HasPrefix(pdf, []byte("%PDF")) {
		return nil, refused{"FormTxt answered but wrote no PDF, so FormLedger drew the plain page."}
	}
	return pdf, nil
}

type refused struct{ why string }

func (r refused) Error() string { return r.why }

func (refused) Is(target error) bool { return target == ErrUnavailable }
