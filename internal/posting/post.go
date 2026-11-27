package posting

import (
	"context"
	"database/sql"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Service struct {
	st  *store.Store
	log *audit.Log
}

func New(st *store.Store, log *audit.Log) *Service {
	return &Service{st: st, log: log}
}

type Actor struct {
	Who  audit.Actor
	Peer string
}

func (s *Service) record(ctx context.Context, q store.Querier, a Actor, action, entryID, outcome string, detail map[string]any) error {
	return s.log.Record(ctx, q, audit.Entry{
		Actor: a.Who, Action: action, ObjectKind: "journal_entry", ObjectID: entryID,
		Outcome: outcome, Peer: a.Peer, Detail: detail,
	})
}

func (s *Service) refused(ctx context.Context, a Actor, action, entryID string, err error) error {
	r, ok := IsRefusal(err)
	if !ok {
		return err
	}
	if rerr := s.record(ctx, nil, a, action, entryID, audit.Refused, map[string]any{"code": r.Code, "message": r.Message}); rerr != nil {
		return rerr
	}
	return err
}

func postInTx(ctx context.Context, tx *sql.Tx, e *Entry, a Actor) error {
	p, err := checkEntry(ctx, tx, e)
	if err != nil {
		return err
	}
	number, err := nextNumber(ctx, tx, JournalPrefix, p.FiscalYearID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE journal_entries SET status = 'posted', number = ?, period_id = ?, posted_by = ?, posted_at = ?
		WHERE id = ? AND status = 'draft'`, number, p.ID, a.Who.ID, store.NowMS(), e.ID)
	return err
}

func (s *Service) Post(ctx context.Context, entryID string, a Actor) (*Entry, error) {
	var out *Entry
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		e, err := loadEntry(ctx, tx, entryID)
		if err != nil {
			return err
		}
		if err := postInTx(ctx, tx, e, a); err != nil {
			return err
		}
		if out, err = loadEntry(ctx, tx, entryID); err != nil {
			return err
		}
		return s.record(ctx, tx, a, "journal.post", entryID, audit.OK, map[string]any{"number": *out.Number})
	})
	if err != nil {
		return nil, s.refused(ctx, a, "journal.post", entryID, err)
	}
	return out, nil
}
