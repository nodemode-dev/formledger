package printout

import (
	"bytes"
	"encoding/json"
	"strconv"
	"time"

	"github.com/go-pdf/fpdf"
)

type StatementLine struct {
	Date    string `json:"date"`
	Kind    string `json:"kind"`
	Number  string `json:"number"`
	Debit   int64  `json:"debit"`
	Credit  int64  `json:"credit"`
	Balance int64  `json:"balance"`
}

type Statement struct {
	Company  string `json:"-"`
	Customer struct {
		Code string `json:"code"`
		Name string `json:"name"`
	} `json:"customer"`
	Currency string          `json:"currency"`
	From     string          `json:"from"`
	To       string          `json:"to"`
	Opening  int64           `json:"opening"`
	Lines    []StatementLine `json:"lines"`
	Closing  int64           `json:"closing"`
}

func DecodeStatement(raw []byte, company string) (*Statement, error) {
	var s Statement
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	s.Company = company
	return &s, nil
}

var eventWords = map[string]string{"invoice": "Invoice", "payment": "Payment", "invoice_cancelled": "Invoice cancelled", "payment_cancelled": "Payment cancelled"}

func (plain) Statement(s *Statement) ([]byte, error) {
	pdf := fpdf.New("P", "mm", PageSize(s.Currency), "")
	tr := pdf.UnicodeTranslatorFromDescriptor("cp1252")
	t := func(v string) string { return tr(printable(v)) }
	stamp, err := time.Parse("2006-01-02", s.To)
	if err != nil {
		stamp = time.Unix(0, 0)
	}
	pdf.SetCreationDate(stamp.UTC())
	pdf.SetModificationDate(stamp.UTC())
	pdf.SetCatalogSort(true)
	pdf.SetCreator("FormLedger", true)
	pdf.SetTitle("Statement "+s.Customer.Code, true)
	pdf.SetMargins(margin, margin, margin)
	pdf.SetAutoPageBreak(false, margin)
	pdf.AliasNbPages("{nb}")
	pw, ph := pdf.GetPageSize()
	inner := pw - 2*margin
	cols := []float64{24, 34, inner - 24 - 34 - 30 - 30 - 32, 30, 30, 32}
	heads := []string{"Date", "Number", "Description", "Debit", "Credit", "Balance"}
	align := []string{"L", "L", "L", "R", "R", "R"}
	pdf.SetFooterFunc(func() {
		pdf.SetY(-11)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(130, 130, 130)
		pdf.CellFormat(inner/2, 4, t("Statement "+s.Customer.Code), "", 0, "L", false, 0, "")
		pdf.CellFormat(inner/2, 4, "Page "+strconv.Itoa(pdf.PageNo())+" of {nb}", "", 0, "R", false, 0, "")
		pdf.SetTextColor(30, 30, 30)
	})
	head := func() {
		pdf.SetFont("Helvetica", "B", 8.5)
		pdf.SetFillColor(240, 240, 240)
		pdf.SetDrawColor(200, 200, 200)
		x, y := margin, pdf.GetY()
		for i, h := range heads {
			pdf.SetXY(x, y)
			pdf.CellFormat(cols[i], 7, h, "B", 0, align[i], true, 0, "")
			x += cols[i]
		}
		pdf.SetXY(margin, y+7)
		pdf.SetFont("Helvetica", "", 8.5)
		pdf.SetDrawColor(225, 225, 225)
	}
	cur := s.Currency
	blank := func(v int64) string {
		if v == 0 {
			return ""
		}
		return amount(v, cur)
	}
	bottom := ph - margin - 6
	row := func(cells []string, bold bool) {
		h := lineH + 2*rowPad
		if pdf.GetY()+h > bottom {
			pdf.AddPage()
			pdf.SetY(margin)
			head()
		}
		style := ""
		if bold {
			style = "B"
		}
		pdf.SetFont("Helvetica", style, 8.5)
		y, x := pdf.GetY(), margin
		for i, c := range cells {
			pdf.SetXY(x, y+rowPad)
			pdf.CellFormat(cols[i], lineH, c, "", 0, align[i], false, 0, "")
			x += cols[i]
		}
		pdf.Line(margin, y+h, margin+inner, y+h)
		pdf.SetXY(margin, y+h)
	}

	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 15)
	pdf.CellFormat(inner*0.6, 8, t(s.Company), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 18)
	pdf.CellFormat(inner*0.4, 8, "Statement", "", 1, "R", false, 0, "")
	pdf.Ln(4)
	topY := pdf.GetY()
	pdf.SetFont("Helvetica", "B", 8.5)
	pdf.SetTextColor(110, 110, 110)
	pdf.CellFormat(inner*0.55, 5, "Customer", "", 2, "L", false, 0, "")
	pdf.SetTextColor(30, 30, 30)
	pdf.SetFont("Helvetica", "B", 10.5)
	for _, part := range wrap(pdf.GetStringWidth, t(s.Customer.Name), inner*0.55) {
		pdf.CellFormat(inner*0.55, 5, part, "", 1, "L", false, 0, "")
	}
	pdf.SetFont("Helvetica", "", 9)
	pdf.CellFormat(inner*0.55, 5, t(s.Customer.Code), "", 1, "L", false, 0, "")
	leftEnd := pdf.GetY()
	from := s.From
	if from == "" {
		from = "first entry"
	}
	pdf.SetY(topY)
	for _, m := range [][2]string{{"From", from}, {"To", s.To}, {"Currency", cur}, {"Balance due", amount(s.Closing, cur)}} {
		pdf.SetX(margin + inner*0.6)
		pdf.SetFont("Helvetica", "", 9)
		pdf.SetTextColor(110, 110, 110)
		pdf.CellFormat(inner*0.18, 5, m[0], "", 0, "L", false, 0, "")
		pdf.SetTextColor(30, 30, 30)
		pdf.SetFont("Helvetica", "B", 9)
		pdf.CellFormat(inner*0.22, 5, t(m[1]), "", 1, "R", false, 0, "")
	}
	pdf.SetY(max(leftEnd, pdf.GetY()) + 8)
	head()
	row([]string{s.From, "", "Opening balance", "", "", amount(s.Opening, cur)}, true)
	for _, l := range s.Lines {
		word := eventWords[l.Kind]
		if word == "" {
			word = l.Kind
		}
		row([]string{l.Date, t(l.Number), word, blank(l.Debit), blank(l.Credit), amount(l.Balance, cur)}, false)
	}
	row([]string{s.To, "", "Closing balance", "", "", amount(s.Closing, cur)}, true)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
