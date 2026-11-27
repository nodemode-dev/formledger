package coa

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

const selectAccount = `SELECT a.id, a.code, a.name, a.type, COALESCE(a.parent_id, ''), COALESCE(p.code, ''),
	a.is_group, a.is_cash, a.currency, a.active, a.created_at, a.updated_at
	FROM accounts a LEFT JOIN accounts p ON p.id = a.parent_id`

type scanner interface {
	Scan(dest ...any) error
}

func scan(row scanner) (Account, error) {
	var a Account
	var group, cash, active int
	err := row.Scan(&a.ID, &a.Code, &a.Name, &a.Type, &a.ParentID, &a.ParentCode, &group, &cash, &a.Currency, &active, &a.CreatedAt, &a.UpdatedAt)
	a.IsGroup, a.IsCash, a.Active = group == 1, cash == 1, active == 1
	return a, err
}

func notFound(what string) *httpx.APIError {
	return httpx.Fail(http.StatusNotFound, "account_not_found", "no account "+what)
}

func (s *Service) reader(q store.Querier) store.Querier {
	if q == nil {
		return s.st.R
	}
	return q
}

func (s *Service) Get(ctx context.Context, q store.Querier, id string) (Account, error) {
	a, err := scan(s.reader(q).QueryRowContext(ctx, selectAccount+` WHERE a.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return a, notFound("with id " + id)
	}
	return a, err
}

func (s *Service) ByCode(ctx context.Context, q store.Querier, code string) (Account, error) {
	a, err := scan(s.reader(q).QueryRowContext(ctx, selectAccount+` WHERE a.code = ?`, code))
	if errors.Is(err, sql.ErrNoRows) {
		return a, notFound("with code " + code)
	}
	return a, err
}

func (s *Service) Resolve(ctx context.Context, q store.Querier, code string) (Account, error) {
	a, err := s.ByCode(ctx, q, code)
	var api *httpx.APIError
	if errors.As(err, &api) && api.Status == http.StatusNotFound {
		return a, invalid("unknown_account", "no account with code "+code)
	}
	return a, err
}

func (s *Service) List(ctx context.Context, q store.Querier) ([]Account, error) {
	rows, err := s.reader(q).QueryContext(ctx, selectAccount+` ORDER BY a.code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Account{}
	for rows.Next() {
		a, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Service) count(ctx context.Context, q store.Querier) (int, error) {
	var n int
	err := s.reader(q).QueryRowContext(ctx, `SELECT COUNT(*) FROM accounts`).Scan(&n)
	return n, err
}

type Node struct {
	Account
	Children []*Node `json:"children"`
}

func Tree(list []Account) []*Node {
	nodes := make(map[string]*Node, len(list))
	for _, a := range list {
		nodes[a.ID] = &Node{Account: a, Children: []*Node{}}
	}
	roots := []*Node{}
	for _, a := range list {
		n := nodes[a.ID]
		if p, ok := nodes[a.ParentID]; ok {
			p.Children = append(p.Children, n)
			continue
		}
		roots = append(roots, n)
	}
	return roots
}
