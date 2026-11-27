package salesflow

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/posting"
)

func pickDate(date string) (string, error) {
	if date == "" {
		return posting.Today(), nil
	}
	if !posting.ValidDate(date) {
		return "", httpx.Fail(http.StatusBadRequest, "bad_date", "date must be a calendar date written YYYY-MM-DD")
	}
	return date, nil
}

func (s *Service) MakeOrder(ctx context.Context, quoteID, date string, again bool, a Actor) (*Doc, error) {
	date, err := pickDate(date)
	if err != nil {
		return nil, err
	}
	return s.run(ctx, a, "sales.make_order", quoteID, func(tx *sql.Tx) (*Doc, map[string]any, error) {
		q, err := loadDoc(ctx, tx, quoteID)
		if err != nil {
			return nil, nil, err
		}
		if q.Kind != "quote" {
			return nil, nil, refuse(CodeWrongKind, fmt.Sprintf("%s is an %s; an order is made from a quote", label(q), q.Kind))
		}
		if q.Status != "posted" {
			return nil, nil, refuse(CodeNotConfirmed, fmt.Sprintf("%s is %s; an order is made only from a confirmed quote", label(q), q.Status))
		}
		if !again {
			if err := checkNoLiveDependent(ctx, tx, q, ""); err != nil {
				return nil, nil, err
			}
		}
		id, err := copyDoc(ctx, tx, q, link{kind: "order", date: date, sourceID: &q.ID}, a)
		if err != nil {
			return nil, nil, err
		}
		out, err := loadDoc(ctx, tx, id)
		return out, map[string]any{"order": id, "quote": label(q), "again": again}, err
	})
}
