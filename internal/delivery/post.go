package delivery

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/series"
	"github.com/nodemode-ai/formledger/internal/stock"
	"github.com/nodemode-ai/formledger/internal/store"
)

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

type pair struct{ cogs, inventory string }

func (s *Service) issue(ctx context.Context, tx *sql.Tx, n *Note, a posting.Actor) ([]posting.NewLine, string, int64, error) {
	var order []pair
	by := map[pair]int64{}
	var total int64
	for _, l := range n.Lines {
		inv, cogs, ok, err := stock.IsStocked(ctx, tx, l.ItemID)
		if err != nil {
			return nil, "", 0, err
		}
		if !ok {
			return nil, "", 0, refuse("item_not_stocked", fmt.Sprintf("line %d: item %s is no longer stocked", l.LineNo, l.ItemID))
		}
		m, err := stock.IssueIn(ctx, tx, stock.Move{ItemID: l.ItemID, WarehouseID: n.WarehouseID, Date: n.Date,
			QtyMilli: l.QuantityMilli, SourceKind: SourceKind, SourceID: n.ID}, a.Who.ID)
		if err != nil {
			return nil, "", 0, err
		}
		v := abs(m.Value)
		if _, err := tx.ExecContext(ctx, `UPDATE delivery_lines SET unit_cost = ?, value = ? WHERE id = ?`, m.UnitCost, v, l.ID); err != nil {
			return nil, "", 0, err
		}
		p := pair{cogs, inv}
		if _, seen := by[p]; !seen {
			order = append(order, p)
		}
		by[p] += v
		total += v
	}
	var currency string
	if len(order) > 0 {
		if err := tx.QueryRowContext(ctx, `SELECT currency FROM accounts WHERE id = ?`, order[0].inventory).Scan(&currency); err != nil {
			return nil, "", 0, fmt.Errorf("inventory account %s: %w", order[0].inventory, err)
		}
	}
	var lines []posting.NewLine
	for _, p := range order {
		lines = append(lines, posting.NewLine{AccountID: p.cogs, Debit: by[p]})
	}
	for _, p := range order {
		lines = append(lines, posting.NewLine{AccountID: p.inventory, Credit: by[p]})
	}
	return lines, currency, total, nil
}

func checkOrderStands(ctx context.Context, q store.Querier, n *Note) error {
	_, status, _, number, err := orderHead(ctx, q, n.SalesOrderID)
	if err != nil || status == "posted" {
		return err
	}
	ref := n.SalesOrderID
	if number != nil {
		ref = *number
	}
	return refuse("not_confirmed_order", fmt.Sprintf("order %s is %s; a delivery note is posted only while its order is confirmed, so delete this draft", ref, status))
}

func (s *Service) Post(ctx context.Context, noteID string, a posting.Actor) (*Note, error) {
	var out *Note
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		n, err := loadNote(ctx, tx, noteID)
		if err != nil {
			return err
		}
		if n.Status != "draft" {
			return httpx.Fail(http.StatusConflict, "not_draft", fmt.Sprintf("delivery note %s is %s; only a draft note can be posted", n.ID, n.Status))
		}
		if len(n.Lines) == 0 {
			return refuse("no_lines", "a delivery note needs at least one line to post")
		}
		if err := checkOrderStands(ctx, tx, n); err != nil {
			return err
		}
		number, err := series.Next(ctx, tx, Prefix, "", n.Date)
		if err != nil {
			return err
		}
		lines, currency, total, err := s.issue(ctx, tx, n, a)
		if err != nil {
			return err
		}
		for i := range lines {
			lines[i].Memo = number
		}
		e, err := posting.PostNew(ctx, tx, posting.NewEntry{
			Date: n.Date, Currency: currency, Lines: lines, Memo: "Delivery note " + number + " · cost of goods sold",
		}, a)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE delivery_notes SET status = 'posted', number = ?, journal_entry_id = ?, posted_by = ?, posted_at = ?
			WHERE id = ? AND status = 'draft'`, number, e.ID, a.Who.ID, store.NowMS(), n.ID); err != nil {
			return err
		}
		if out, err = loadNote(ctx, tx, n.ID); err != nil {
			return err
		}
		return s.record(ctx, tx, a, "delivery.post", n.ID, audit.OK, map[string]any{
			"number": number, "entryId": e.ID, "entryNumber": *e.Number, "value": total,
		})
	})
	if err != nil {
		return nil, s.refused(ctx, a, "delivery.post", noteID, err)
	}
	return out, nil
}
