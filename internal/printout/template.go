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

const TemplateUsage = "formtxt-template [invoice|statement] [--out FILE]"

type shippedTemplate struct {
	title string
	doc   []byte
}

var shipped = map[string]shippedTemplate{
	"invoice":   {"FormLedger invoice template", invoiceTemplate},
	"statement": {"FormLedger statement template", statementTemplate},
}

func Template(kind string) ([]byte, error) {
	t, ok := shipped[kind]
	if !ok {
		return nil, errors.New("FormLedger ships a FormTxt template for invoice and statement only")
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
	if _, err = doc.Write(t.doc); err != nil {
		return nil, err
	}
	if err = z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func TemplateCommand(args []string, stdout io.Writer) error {
	kind, file := "invoice", ""
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--out" && i+1 < len(args):
			i++
			file = args[i]
		case len(a) > 6 && a[:6] == "--out=":
			file = a[6:]
		case a == "invoice" || a == "statement":
			kind = a
		default:
			return errors.New("usage: " + TemplateUsage)
		}
	}
	if file == "" {
		file = "formledger-" + kind + ".ftxt"
	}
	data, err := Template(kind)
	if err != nil {
		return err
	}
	if file == "-" {
		_, err = stdout.Write(data)
		return err
	}
	if err = os.WriteFile(file, data, 0o644); err != nil {
		return err
	}
	abs, _ := filepath.Abs(file)
	_, err = fmt.Fprintf(stdout, "wrote %s\nOpen it in FormTxt with File > Open or import file. FormLedger then finds the document named %q by itself.\n", abs, shipped[kind].title)
	return err
}

func findShipped(base, kind string) (string, error) {
	t, ok := shipped[kind]
	if !ok {
		return "", ErrUnavailable
	}
	title := t.title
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
		return "", refused{"FormTxt holds no document named " + title + ", so FormLedger drew the plain page. Run ./formledger formtxt-template " + kind + ", open the file it writes in FormTxt with File > Open or import file, then print again."}
	}
	return id, nil
}
