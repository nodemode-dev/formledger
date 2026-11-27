package purchaseflow

import (
	"context"
	"database/sql"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Service struct {
	st  *store.Store
	log *audit.Log
}

func New(st *store.Store, log *audit.Log) *Service {
	return &Service{st: st, log: log}
}

type Actor = posting.Actor

func (s *Service) record(ctx context.Context, q store.Querier, a Actor, action, docID, outcome string, detail map[string]any) error {
	return s.log.Record(ctx, q, audit.Entry{
		Actor: a.Who, Action: action, ObjectKind: "purchase_doc", ObjectID: docID,
		Outcome: outcome, Peer: a.Peer, Detail: detail,
	})
}

func (s *Service) refused(ctx context.Context, a Actor, action, docID string, err error) error {
	r, ok := IsRefusal(err)
	if !ok {
		return err
	}
	if rerr := s.record(ctx, nil, a, action, docID, audit.Refused, map[string]any{"code": r.Code, "message": r.Message}); rerr != nil {
		return rerr
	}
	return err
}

func (s *Service) run(ctx context.Context, a Actor, action, docID string, fn func(tx *sql.Tx) (*Doc, map[string]any, error)) (*Doc, error) {
	var out *Doc
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		d, detail, err := fn(tx)
		if err != nil {
			return err
		}
		out = d
		return s.record(ctx, tx, a, action, docID, audit.OK, detail)
	})
	if err != nil {
		return nil, s.refused(ctx, a, action, docID, err)
	}
	return out, nil
}
