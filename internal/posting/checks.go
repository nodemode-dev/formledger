package posting

import (
	"fmt"
	"math"
)

func checkDraft(e *Entry) error {
	if e.Status != "draft" {
		return refuse("not_draft", fmt.Sprintf("entry %s is %s; only a draft can be posted", e.ID, e.Status))
	}
	return nil
}

func checkLineCount(e *Entry) error {
	if len(e.Lines) < 2 {
		return refuse("too_few_lines", fmt.Sprintf("an entry needs at least two lines to post; this one has %d", len(e.Lines)))
	}
	return nil
}

func checkSides(e *Entry) error {
	for _, l := range e.Lines {
		if (l.Debit > 0) == (l.Credit > 0) || l.Debit < 0 || l.Credit < 0 {
			return refuse("line_sides", fmt.Sprintf("line %d must have an amount on exactly one side, debit or credit", l.LineNo))
		}
	}
	return nil
}

func totals(e *Entry) (debit, credit int64, err error) {
	for _, l := range e.Lines {
		if debit > math.MaxInt64-l.Debit || credit > math.MaxInt64-l.Credit {
			return 0, 0, refuse("total_too_large", "the entry's totals are too large to store")
		}
		debit += l.Debit
		credit += l.Credit
	}
	return debit, credit, nil
}

func checkBalanced(e *Entry) error {
	d, c, err := totals(e)
	if err != nil {
		return err
	}
	if d != c {
		diff := d - c
		side := "debits exceed credits"
		if diff < 0 {
			diff, side = -diff, "credits exceed debits"
		}
		return refuse("unbalanced", fmt.Sprintf("the entry does not balance: debits %d, credits %d, %s by %d minor units of %s", d, c, side, diff, e.Currency))
	}
	return nil
}

func checkNonZero(e *Entry) error {
	d, _, err := totals(e)
	if err != nil {
		return err
	}
	if d == 0 {
		return refuse("zero_total", "the entry's total is zero")
	}
	return nil
}
