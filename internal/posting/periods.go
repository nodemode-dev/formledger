package posting

import (
	"context"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/store"
)

func checkInPeriod(date string, p *Period) error {
	if p == nil {
		return refuse("no_period", fmt.Sprintf("%s falls in no period of any fiscal year; add the year under Setup, Fiscal Years and Periods", date))
	}
	return nil
}

func checkPeriodOpen(p *Period) error {
	if p.Status != "open" {
		return refuse("period_locked", fmt.Sprintf("period %s is locked", p.Name))
	}
	return nil
}

func checkEntry(ctx context.Context, q store.Querier, e *Entry) (*Period, error) {
	for _, c := range []func(*Entry) error{checkDraft, checkLineCount, checkSides, checkBalanced, checkNonZero} {
		if err := c(e); err != nil {
			return nil, err
		}
	}
	if err := checkAccounts(ctx, q, e); err != nil {
		return nil, err
	}
	p, err := periodFor(ctx, q, e.Date)
	if err != nil {
		return nil, err
	}
	if err := checkInPeriod(e.Date, p); err != nil {
		return nil, err
	}
	if err := checkPeriodOpen(p); err != nil {
		return nil, err
	}
	return p, nil
}
