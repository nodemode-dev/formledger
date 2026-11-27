package purchase

import (
	"errors"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/money"
)

const (
	milli     = 1000
	basisPts  = 10000
	errAmount = "the amounts are too large for this ledger"
)

func overflow(where string) error {
	return refuse("overflow", where+": "+errAmount)
}

func LineAmounts(quantityMilli, unitPrice, rateBP int64) (subtotal, tax, total int64, err error) {
	subtotal, err = money.MulRate(unitPrice, quantityMilli, milli, money.HalfUp)
	if err != nil {
		return 0, 0, 0, err
	}
	tax, err = money.MulRate(subtotal, rateBP, basisPts, money.HalfUp)
	if err != nil {
		return 0, 0, 0, err
	}
	total, err = money.AddMinor(subtotal, tax)
	return subtotal, tax, total, err
}

type Totals struct {
	Subtotal int64
	Tax      int64
	Total    int64
}

func ApplyTotals(ls []Line) (Totals, error) {
	var t Totals
	for i := range ls {
		where := fmt.Sprintf("line %d", i+1)
		s, x, tot, err := LineAmounts(ls[i].QuantityMilli, ls[i].UnitPrice, ls[i].RateBP)
		if err != nil {
			if errors.Is(err, money.ErrOverflow) {
				return t, overflow(where)
			}
			return t, err
		}
		ls[i].LineSubtotal, ls[i].LineTax, ls[i].LineTotal = s, x, tot
		if t.Subtotal, err = money.AddMinor(t.Subtotal, s); err != nil {
			return t, overflow("subtotal")
		}
		if t.Tax, err = money.AddMinor(t.Tax, x); err != nil {
			return t, overflow("tax total")
		}
		if t.Total, err = money.AddMinor(t.Total, tot); err != nil {
			return t, overflow("total")
		}
	}
	return t, nil
}
