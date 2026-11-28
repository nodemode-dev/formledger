package printout

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

//go:embed formtxt_invoice.json
var invoiceTemplate []byte

//go:embed formtxt_statement.json
var statementTemplate []byte

//go:embed formtxt_quote.json
var quoteTemplate []byte

//go:embed formtxt_order.json
var orderTemplate []byte

//go:embed formtxt_purchase_order.json
var purchaseOrderTemplate []byte

//go:embed formtxt_purchase_invoice.json
var purchaseInvoiceTemplate []byte

//go:embed formtxt_goods_receipt.json
var goodsReceiptTemplate []byte

const TemplateUsage = "formtxt-template [KIND] [--a4] [--out FILE], or formtxt-template --all [--out DIR]; KIND is " + templateKinds

const templateKinds = "quote, order, invoice, purchase-order, purchase-invoice, goods-receipt or statement"

type shippedTemplate struct {
	title string
	doc   []byte
}

var shipped = map[string]shippedTemplate{
	"quote":            {"FormLedger quote template", quoteTemplate},
	"order":            {"FormLedger order template", orderTemplate},
	"invoice":          {"FormLedger invoice template", invoiceTemplate},
	"purchase-order":   {"FormLedger purchase order template", purchaseOrderTemplate},
	"purchase-invoice": {"FormLedger purchase invoice template", purchaseInvoiceTemplate},
	"goods-receipt":    {"FormLedger goods receipt template", goodsReceiptTemplate},
	"statement":        {"FormLedger statement template", statementTemplate},
}

var shippedOrder = []string{"quote", "order", "invoice", "purchase-order", "purchase-invoice", "goods-receipt", "statement"}

func templateTitle(kind, size string) string {
	if size == "A4" {
		return shipped[kind].title + " (A4)"
	}
	return shipped[kind].title
}

func sized(raw []byte, kind, size string) ([]byte, error) {
	if size != "A4" {
		return raw, nil
	}
	var d map[string]any
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, err
	}
	d["title"] = templateTitle(kind, size)
	d["id"] = fmt.Sprint(d["id"], "a4")
	secs, _ := d["sections"].([]any)
	for _, s := range secs {
		sec, _ := s.(map[string]any)
		if sec == nil {
			continue
		}
		sec["page"] = map[string]any{"size": "a4", "width": 595.28, "height": 841.89, "orientation": "portrait"}
		if m, ok := sec["margins"].(map[string]any); ok {
			m["left"], m["right"] = 51.64, 51.64
		}
	}
	return json.Marshal(d)
}

func Template(kind, size string) ([]byte, error) {
	t, ok := shipped[kind]
	if !ok {
		return nil, errors.New("FormLedger ships a FormTxt template for " + templateKinds + " only")
	}
	body, err := sized(t.doc, kind, size)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	mt, err := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store, Modified: time.Unix(0, 0).UTC()})
	if err != nil {
		return nil, err
	}
	if _, err = io.WriteString(mt, "application/x-formtxt"); err != nil {
		return nil, err
	}
	doc, err := z.CreateHeader(&zip.FileHeader{Name: "document.json", Method: zip.Deflate, Modified: time.Unix(0, 0).UTC()})
	if err != nil {
		return nil, err
	}
	if _, err = doc.Write(body); err != nil {
		return nil, err
	}
	if err = z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func TemplateCommand(args []string, stdout io.Writer) error {
	kind, file, size, all := "invoice", "", "Letter", false
	for i := 0; i < len(args); i++ {
		a := args[i]
		_, known := shipped[a]
		switch {
		case a == "--out" && i+1 < len(args):
			i++
			file = args[i]
		case len(a) > 6 && a[:6] == "--out=":
			file = a[6:]
		case a == "--a4":
			size = "A4"
		case a == "--all":
			all = true
		case known:
			kind = a
		default:
			return errors.New("usage: " + TemplateUsage)
		}
	}
	if all {
		dir := file
		if dir == "" {
			dir = "."
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		for _, k := range shippedOrder {
			for _, s := range []string{"Letter", "A4"} {
				name := "formledger-" + k + ".ftxt"
				if s == "A4" {
					name = "formledger-" + k + "-a4.ftxt"
				}
				if err := writeTemplate(filepath.Join(dir, name), k, s, stdout); err != nil {
					return err
				}
			}
		}
		_, err := fmt.Fprintln(stdout, "Open the files for the kinds and page sizes you print in FormTxt with File > Open or import file. Letter is used for USD documents, A4 for every other currency.")
		return err
	}
	if file == "" {
		file = "formledger-" + kind + ".ftxt"
		if size == "A4" {
			file = "formledger-" + kind + "-a4.ftxt"
		}
	}
	if file == "-" {
		data, err := Template(kind, size)
		if err != nil {
			return err
		}
		_, err = stdout.Write(data)
		return err
	}
	if err := writeTemplate(file, kind, size, stdout); err != nil {
		return err
	}
	_, err := fmt.Fprintf(stdout, "Open it in FormTxt with File > Open or import file. FormLedger then finds the document named %q by itself for %s documents.\n", templateTitle(kind, size), sizeWords(size))
	return err
}

func sizeWords(size string) string {
	if size == "A4" {
		return "non-USD"
	}
	return "USD"
}

func writeTemplate(file, kind, size string, stdout io.Writer) error {
	data, err := Template(kind, size)
	if err != nil {
		return err
	}
	if err = os.WriteFile(file, data, 0o644); err != nil {
		return err
	}
	abs, _ := filepath.Abs(file)
	_, err = fmt.Fprintf(stdout, "wrote %s (%s, %s)\n", abs, templateTitle(kind, size), size)
	return err
}

func findShipped(base, kind, size string) (string, error) {
	if _, ok := shipped[kind]; !ok {
		return "", ErrUnavailable
	}
	title := templateTitle(kind, size)
	resp, err := (&http.Client{Timeout: 13 * time.Second}).Get(base + "/api/documents")
	if err != nil {
		return "", ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", ErrUnavailable
	}
	var list struct {
		Documents []struct {
			ID       string  `json:"id"`
			Title    string  `json:"title"`
			Modified float64 `json:"modified"`
		} `json:"documents"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&list) != nil {
		return "", ErrUnavailable
	}
	id, newest := "", -1.0
	for _, d := range list.Documents {
		if d.Title == title && d.Modified > newest {
			id, newest = d.ID, d.Modified
		}
	}
	if id == "" {
		flag := ""
		if size == "A4" {
			flag = " --a4"
		}
		return "", refused{"FormTxt holds no document named " + title + ", so FormLedger drew the plain page. Run ./formledger formtxt-template " + kind + flag + ", open the file it writes in FormTxt with File > Open or import file, then print again."}
	}
	return id, nil
}
