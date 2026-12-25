package reports

import "sort"

type sideTotals struct {
	Currency string `json:"currency"`
	Debit    int64  `json:"debit"`
	Credit   int64  `json:"credit"`
	Balanced bool   `json:"balanced"`
}

func addSides(list []sideTotals, currency string, debit, credit int64) []sideTotals {
	for _, t := range list {
		if t.Currency == currency {
			return list
		}
	}
	list = append(list, sideTotals{currency, debit, credit, debit == credit})
	sort.Slice(list, func(i, j int) bool { return list[i].Currency < list[j].Currency })
	return list
}

func oneCurrency(list []sideTotals) (debit, credit *int64) {
	switch len(list) {
	case 0:
		return new(int64), new(int64)
	case 1:
		return &list[0].Debit, &list[0].Credit
	}
	return nil, nil
}

func allBalanced(list []sideTotals) bool {
	for _, t := range list {
		if !t.Balanced {
			return false
		}
	}
	return true
}

type perCurrency map[string]int64

func currencies(sets ...perCurrency) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range sets {
		for c := range s {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	sort.Strings(out)
	return out
}
