package purchaseflow

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/orderlink"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/series"
	"github.com/nodemode-ai/formledger/internal/stock"
	"github.com/nodemode-ai/formledger/internal/store"
)

type sums struct {
	order []string
	by    map[string]int64
}

func (s *sums) add(key string, v int64) {
	if s.by == nil {
		s.by = map[string]int64{}
	}
	if _, ok := s.by[key]; !ok {
		s.order = append(s.order, key)
	}
	s.by[key] += v
}

func receiveLines(ctx context.Context, tx *sql.Tx, d *Doc, a Actor) (*sums, int64, int, error) {
	inv := &sums{}
	var total int64
	moved := 0
	for _, l := range d.Lines {
		if l.ItemID == nil {
			continue
		}
		account, _, stocked, err := stock.IsStocked(ctx, tx, *l.ItemID)
		if err != nil {
			return nil, 0, 0, err
		}
		if !stocked {
			continue
		}
		m, err := stock.ReceiveIn(ctx, tx, stock.Move{
			ItemID: *l.ItemID, WarehouseID: *d.WarehouseID, Date: d.Date,
			QtyMilli: l.QuantityMilli, UnitCost: l.UnitPrice, SourceKind: SourceReceipt, SourceID: d.ID,
		}, a.Who.ID)
		if err != nil {
			return nil, 0, 0, err
		}
		inv.add(account, m.Value)
		total += m.Value
		moved++
	}
	return inv, total, moved, nil
}

func receiptEntry(ctx context.Context, tx *sql.Tx, d *Doc, inv *sums, total int64, number string, a Actor) (*posting.Entry, error) {
	grni, err := grniAccount(ctx, tx)
	if err != nil {
		return nil, err
	}
	lines := []posting.NewLine{}
	for _, acct := range inv.order {
		if v := inv.by[acct]; v != 0 {
			lines = append(lines, posting.NewLine{AccountID: acct, Debit: v, Memo: number})
		}
	}
	lines = append(lines, posting.NewLine{AccountID: grni, Credit: total, Memo: number})
	return posting.PostNew(ctx, tx, posting.NewEntry{
		Date: d.Date, Currency: d.Currency, Lines: lines, Memo: "Goods receipt " + number,
	}, a)
}

func (s *Service) PostReceipt(ctx context.Context, id string, a Actor) (*Doc, error) {
	return s.run(ctx, a, "receipt.post", id, func(tx *sql.Tx) (*Doc, map[string]any, error) {
		d, err := loadDoc(ctx, tx, id)
		if err != nil {
			return nil, nil, err
		}
		if err := checkReceipt(d); err != nil {
			return nil, nil, err
		}
		for _, c := range []func(*Doc) error{checkDraft, checkLines, checkTotals} {
			if err := c(d); err != nil {
				return nil, nil, err
			}
		}
		if d.WarehouseID == nil {
			return nil, nil, refuse(CodeWarehouseNeeded, fmt.Sprintf("%s names no warehouse", label(d)))
		}
		if err := checkSupplier(ctx, tx, d); err != nil {
			return nil, nil, err
		}
		if d.SourceID != nil {
			o, err := loadHead(ctx, tx, *d.SourceID)
			if err != nil {
				return nil, nil, err
			}
			if o.Status != "posted" {
				return nil, nil, refuse(CodeNotConfirmed, fmt.Sprintf("its order %s is %s", label(o), o.Status))
			}
			if err := orderlink.Purchase.CheckWithinOrder(ctx, tx, d.ID); err != nil {
				return nil, nil, err
			}
		}
		number, err := series.Next(ctx, tx, PrefixReceipt, "", d.Date)
		if err != nil {
			return nil, nil, err
		}
		inv, total, moved, err := receiveLines(ctx, tx, d, a)
		if err != nil {
			return nil, nil, err
		}
		detail := map[string]any{"number": number, "moves": moved, "value": total}
		var entryID *string
		if total != 0 {
			e, err := receiptEntry(ctx, tx, d, inv, total, number, a)
			if err != nil {
				return nil, nil, err
			}
			entryID = &e.ID
			detail["entryId"] = e.ID
			detail["entryNumber"] = e.Number
		}
		if _, err := tx.ExecContext(ctx, `UPDATE purchase_docs SET status = 'posted', number = ?, journal_entry_id = ?, posted_by = ?, posted_at = ?
			WHERE id = ? AND status = 'draft'`, number, entryID, a.Who.ID, store.NowMS(), d.ID); err != nil {
			return nil, nil, err
		}
		out, err := loadDoc(ctx, tx, id)
		return out, detail, err
	})
}
