package fiscal

import (
	"net/http"
	"time"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

const (
	DateLayout = "2006-01-02"
	MaxMonths  = 18

	StatusOpen   = "open"
	StatusLocked = "locked"
)

type Year struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	CreatedAt int64  `json:"createdAt"`
}

type Period struct {
	ID           string `json:"id"`
	FiscalYearID string `json:"fiscalYearId"`
	Name         string `json:"name"`
	StartDate    string `json:"startDate"`
	EndDate      string `json:"endDate"`
	Status       string `json:"status"`
	LockedBy     string `json:"lockedBy"`
	LockedAt     int64  `json:"lockedAt"`
}

func ParseDate(s, field string) (time.Time, error) {
	t, err := time.Parse(DateLayout, s)
	if err != nil || t.Format(DateLayout) != s {
		return time.Time{}, httpx.Fail(http.StatusUnprocessableEntity, "bad_date", field+" must be a date written YYYY-MM-DD").With("field", field)
	}
	return t, nil
}

type span struct {
	name       string
	start, end time.Time
}

func months(start, end time.Time) []span {
	var out []span
	for cur := start; !cur.After(end); {
		last := time.Date(cur.Year(), cur.Month()+1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
		if last.After(end) {
			last = end
		}
		out = append(out, span{name: cur.Format("2006-01"), start: cur, end: last})
		cur = last.AddDate(0, 0, 1)
	}
	return out
}
