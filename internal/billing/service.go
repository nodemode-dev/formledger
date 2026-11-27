package billing

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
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

func refuse(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
}

func (s *Service) record(ctx context.Context, q store.Querier, a posting.Actor, action, docID, outcome string, detail map[string]any) error {
	return s.log.Record(ctx, q, audit.Entry{
		Actor: a.Who, Action: action, ObjectKind: "purchase_doc", ObjectID: docID,
		Outcome: outcome, Peer: a.Peer, Detail: detail,
	})
}

func (s *Service) refused(ctx context.Context, a posting.Actor, action, docID string, err error) error {
	r, ok := posting.IsRefusal(err)
	if !ok {
		var api *httpx.APIError
		if !errors.As(err, &api) || api.Status != http.StatusConflict {
			return err
		}
		r = api
	}
	if rerr := s.record(ctx, nil, a, action, docID, audit.Refused, map[string]any{"code": r.Code, "message": r.Message}); rerr != nil {
		return rerr
	}
	return err
}

func addDays(date string, days int64) (string, error) {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return "", err
	}
	return t.AddDate(0, 0, int(days)).Format("2006-01-02"), nil
}
