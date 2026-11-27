package delivery

import (
	"context"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	Prefix     = "DN"
	SourceKind = "delivery_note"
)

type Service struct {
	st  *store.Store
	log *audit.Log
}

func New(st *store.Store, log *audit.Log) *Service {
	return &Service{st: st, log: log}
}

func refuse(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
}

func (s *Service) record(ctx context.Context, q store.Querier, a posting.Actor, action, noteID, outcome string, detail map[string]any) error {
	return s.log.Record(ctx, q, audit.Entry{
		Actor: a.Who, Action: action, ObjectKind: "delivery_note", ObjectID: noteID,
		Outcome: outcome, Peer: a.Peer, Detail: detail,
	})
}

func (s *Service) refused(ctx context.Context, a posting.Actor, action, noteID string, err error) error {
	r, ok := posting.IsRefusal(err)
	if !ok {
		var api *httpx.APIError
		if !errors.As(err, &api) || api.Status != http.StatusConflict {
			return err
		}
		r = api
	}
	if rerr := s.record(ctx, nil, a, action, noteID, audit.Refused, map[string]any{"code": r.Code, "message": r.Message}); rerr != nil {
		return rerr
	}
	return err
}
