package printout

import (
	"bytes"
	"strconv"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/nodemode-ai/formledger/internal/money"
)

const (
	margin = 15.0
	rowPad = 1.2
	lineH  = 4.6
)

type plain struct{}

func PageSize(currency string) string {
	if currency == "USD" || currency == "" {
		return "Letter"
	}
	return "A4"
}

func amount(minor int64, cur string) string { return money.FormatGrouped(minor, cur, ",") }

func quantity(milli int64) string {
	s := strconv.FormatFloat(float64(milli)/1000, 'f', 3, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return s
}

func companyLine(pdf *fpdf.Fpdf, name string, width float64) {
	size := 15.0
	pdf.SetFont("Helvetica", "B", size)
	for size > 6.5 && pdf.GetStringWidth(name) > width-3 {
		size -= 0.5
		pdf.SetFont("Helvetica", "B", size)
	}
	pdf.CellFormat(width, 8, name, "", 0, "L", false, 0, "")
}

func (plain) Name() string { return "plain" }

func (plain) Render(d *Document) ([]byte, error) {
	pdf := fpdf.New("P", "mm", PageSize(d.Currency), "")
	tr := pdf.UnicodeTranslatorFromDescriptor("cp1252")
	t := func(s string) string { return tr(printable(s)) }
	stamp := time.Unix(d.Stamp(), 0).UTC()
	if d.Stamp() > 1e11 {
		stamp = time.UnixMilli(d.Stamp()).UTC()
	}
	pdf.SetCreationDate(stamp)
	pdf.SetModificationDate(stamp)
	pdf.SetCatalogSort(true)
	pdf.SetCreator("FormLedger", true)
	pdf.SetTitle(d.Title()+" "+d.Number, true)
	pdf.SetMargins(margin, margin, margin)
	pdf.SetAutoPageBreak(false, margin)
	pdf.AliasNbPages("{nb}")
	pw, ph := pdf.GetPageSize()
	inner := pw - 2*margin
	cols := []float64{22, inner - 22 - 18 - 26 - 16 - 28, 18, 26, 16, 28}
	heads := []string{"Item", "Description", "Qty", "Unit price", "Tax", "Amount"}
	align := []string{"L", "L", "R", "R", "L", "R"}
	stampWord := map[string]string{"draft": "DRAFT", "cancelled": "CANCELLED"}[d.Status]

	pdf.SetHeaderFunc(func() {
		if stampWord != "" {
			pdf.SetFont("Helvetica", "B", 96)
			pdf.SetTextColor(235, 225, 225)
			pdf.TransformBegin()
			pdf.TransformRotate(35, pw/2, ph/2)
			sw := pdf.GetStringWidth(stampWord)
			pdf.Text(pw/2-sw/2, ph/2+12, stampWord)
			pdf.TransformEnd()
		}
		pdf.SetTextColor(30, 30, 30)
	})
	pdf.SetFooterFunc(func() {
		pdf.SetY(-11)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(130, 130, 130)
		pdf.CellFormat(inner/2, 4, t(d.Title()+" "+d.Number), "", 0, "L", false, 0, "")
		pdf.CellFormat(inner/2, 4, "Page "+strconv.Itoa(pdf.PageNo())+" of {nb}", "", 0, "R", false, 0, "")
		pdf.SetTextColor(30, 30, 30)
	})

	tableHead := func() {
		pdf.SetFont("Helvetica", "B", 8.5)
		pdf.SetFillColor(240, 240, 240)
		pdf.SetDrawColor(200, 200, 200)
		x := margin
		y := pdf.GetY()
		for i, h := range heads {
			pdf.SetXY(x, y)
			pdf.CellFormat(cols[i], 7, h, "B", 0, align[i], true, 0, "")
			x += cols[i]
		}
		pdf.SetXY(margin, y+7)
	}

	pdf.AddPage()
	companyLine(pdf, t(d.Company), inner*0.6)
	pdf.SetFont("Helvetica", "B", 18)
	pdf.CellFormat(inner*0.4, 8, t(d.Title()), "", 1, "R", false, 0, "")
	pdf.Ln(4)

	pdf.SetFont("Helvetica", "", 9)
	party, partyLabel := d.CustomerName, "Bill to"
	code := d.Customer
	if d.Side == "purchase" {
		party, partyLabel, code = d.SupplierName, "Supplier", d.Supplier
	}
	topY := pdf.GetY()
	pdf.SetFont("Helvetica", "B", 8.5)
	pdf.SetTextColor(110, 110, 110)
	pdf.CellFormat(inner*0.55, 5, partyLabel, "", 2, "L", false, 0, "")
	pdf.SetTextColor(30, 30, 30)
	pdf.SetFont("Helvetica", "B", 10.5)
	for _, part := range wrap(pdf.GetStringWidth, t(party), inner*0.55) {
		pdf.CellFormat(inner*0.55, 5, part, "", 1, "L", false, 0, "")
	}
	pdf.SetFont("Helvetica", "", 9)
	if code != "" {
		pdf.CellFormat(inner*0.55, 5, t(code), "", 1, "L", false, 0, "")
	}
	leftEnd := pdf.GetY()

	number := d.Number
	if number == "" {
		number = "not yet numbered"
	}
	meta := [][2]string{{"Number", number}, {"Date", d.Date}}
	if d.DueDate != "" {
		meta = append(meta, [2]string{"Due date", d.DueDate})
	}
	if d.SupplierRef != "" {
		meta = append(meta, [2]string{"Supplier ref", d.SupplierRef})
	}
	meta = append(meta, [2]string{"Currency", d.Currency}, [2]string{"Status", d.Status})
	pdf.SetY(topY)
	for _, m := range meta {
		pdf.SetX(margin + inner*0.6)
		pdf.SetFont("Helvetica", "", 9)
		pdf.SetTextColor(110, 110, 110)
		pdf.CellFormat(inner*0.18, 5, m[0], "", 0, "L", false, 0, "")
		pdf.SetTextColor(30, 30, 30)
		pdf.SetFont("Helvetica", "B", 9)
		pdf.CellFormat(inner*0.22, 5, t(m[1]), "", 1, "R", false, 0, "")
	}
	pdf.SetY(max(leftEnd, pdf.GetY()) + 8)

	bottom := ph - margin - 6
	tableHead()
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetDrawColor(225, 225, 225)
	for _, l := range d.Lines {
		cells := []string{t(l.Item), t(l.Description), quantity(l.QuantityMilli), amount(l.UnitPrice, d.Currency), t(l.TaxRate), amount(l.LineSubtotal, d.Currency)}
		parts := make([][]string, len(cells))
		n := 1
		for i, c := range cells {
			parts[i] = wrap(pdf.GetStringWidth, c, cols[i]-2)
			n = max(n, len(parts[i]))
		}
		h := float64(n)*lineH + 2*rowPad
		if pdf.GetY()+h > bottom {
			pdf.AddPage()
			pdf.SetY(margin)
			tableHead()
			pdf.SetFont("Helvetica", "", 8.5)
			pdf.SetDrawColor(225, 225, 225)
		}
		y := pdf.GetY()
		x := margin
		for i := range cells {
			for k, part := range parts[i] {
				pdf.SetXY(x, y+rowPad+float64(k)*lineH)
				pdf.CellFormat(cols[i], lineH, part, "", 0, align[i], false, 0, "")
			}
			x += cols[i]
		}
		pdf.Line(margin, y+h, margin+inner, y+h)
		pdf.SetXY(margin, y+h)
	}

	totals := [][2]string{{"Subtotal", amount(d.Subtotal, d.Currency)}, {"Tax", amount(d.TaxTotal, d.Currency)}, {"Total " + d.Currency, amount(d.Total, d.Currency)}}
	if pdf.GetY()+24 > bottom {
		pdf.AddPage()
		pdf.SetY(margin)
	}
	pdf.Ln(3)
	for i, tt := range totals {
		pdf.SetX(margin + inner - 80)
		style := ""
		if i == len(totals)-1 {
			style = "B"
			pdf.SetDrawColor(120, 120, 120)
			pdf.Line(margin+inner-80, pdf.GetY(), margin+inner, pdf.GetY())
		}
		pdf.SetFont("Helvetica", style, 9.5)
		pdf.CellFormat(46, 6.5, tt[0], "", 0, "L", false, 0, "")
		pdf.CellFormat(34, 6.5, tt[1], "", 1, "R", false, 0, "")
	}

	if strings.TrimSpace(d.Memo) != "" {
		pdf.Ln(6)
		pdf.SetFont("Helvetica", "B", 8.5)
		pdf.SetTextColor(110, 110, 110)
		pdf.CellFormat(inner, 5, "Notes", "", 1, "L", false, 0, "")
		pdf.SetTextColor(30, 30, 30)
		pdf.SetFont("Helvetica", "", 9)
		for _, part := range wrap(pdf.GetStringWidth, t(d.Memo), inner) {
			if pdf.GetY()+lineH > bottom {
				pdf.AddPage()
				pdf.SetY(margin)
				pdf.SetFont("Helvetica", "", 9)
			}
			pdf.CellFormat(inner, lineH, part, "", 1, "L", false, 0, "")
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
