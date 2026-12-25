package cli

import (
	"encoding/json"
	"net/url"
)

func yearVerbs() []verb {
	return []verb{
		{"add", "NAME START END", "add a fiscal year (dates YYYY-MM-DD); the server makes its monthly periods", yearAdd},
		{"list", "", "list the fiscal years", yearList},
	}
}

func periodVerbs() []verb {
	return []verb{
		{"list", "[--year NAME]", "list periods, of one fiscal year with --year", periodList},
		{"lock", "NAME", "lock a period so nothing posts into it", func(e *env, a []string) error { return periodSet(e, a, "lock") }},
		{"unlock", "NAME", "open a locked period again", func(e *env, a []string) error { return periodSet(e, a, "unlock") }},
	}
}

func yearAdd(e *env, args []string) error {
	pos, err := e.parse(e.flags("year add"), args, 3, 3)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/fiscal-years", nil, map[string]any{"name": pos[0], "startDate": pos[1], "endDate": pos[2]}, nil)
}

func yearList(e *env, args []string) error {
	if _, err := e.parse(e.flags("year list"), args, 0, 0); err != nil {
		return err
	}
	return e.call("GET", "/api/fiscal-years", nil, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, y := range listOf(raw, "fiscalYears", "years", "items") {
			rows = append(rows, []string{str(y, "name"), str(y, "startDate"), str(y, "endDate"), str(y, "id")})
		}
		return printTable(e.out, []string{"NAME", "START", "END", "ID"}, rows)
	})
}

func (e *env) yearID(name string) (string, error) {
	c, err := e.api()
	if err != nil {
		return "", err
	}
	raw, err := c.Do("GET", "/api/fiscal-years", nil, nil)
	if err != nil {
		return "", err
	}
	for _, y := range listOf(raw, "fiscalYears", "years", "items") {
		if str(y, "name") == name || str(y, "id") == name {
			return str(y, "id"), nil
		}
	}
	return "", plain("no fiscal year named %s", name)
}

func periodList(e *env, args []string) error {
	fs := e.flags("period list")
	year := fs.String("year", "", "name of the fiscal year")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	table := func(raw json.RawMessage) error {
		var rows [][]string
		for _, p := range listOf(raw, "periods", "items") {
			rows = append(rows, []string{str(p, "name"), str(p, "startDate"), str(p, "endDate"), str(p, "status"), str(p, "id")})
		}
		return printTable(e.out, []string{"NAME", "START", "END", "STATUS", "ID"}, rows)
	}
	if *year != "" {
		id, err := e.yearID(*year)
		if err != nil {
			return err
		}
		return e.call("GET", "/api/periods", url.Values{"year": {id}}, nil, table)
	}
	c, err := e.api()
	if err != nil {
		return err
	}
	years, err := c.Do("GET", "/api/fiscal-years", nil, nil)
	if err != nil {
		return err
	}
	all := struct {
		Years   []json.RawMessage `json:"years"`
		Periods []json.RawMessage `json:"periods"`
	}{Years: []json.RawMessage{}, Periods: []json.RawMessage{}}
	for _, y := range listOf(years, "fiscalYears", "years", "items") {
		raw, err := c.Do("GET", "/api/periods", url.Values{"year": {str(y, "id")}}, nil)
		if err != nil {
			return err
		}
		var one struct {
			Year    json.RawMessage   `json:"year"`
			Periods []json.RawMessage `json:"periods"`
		}
		if err := decode(raw, &one); err != nil {
			return err
		}
		all.Years = append(all.Years, one.Year)
		all.Periods = append(all.Periods, one.Periods...)
	}
	raw, err := json.Marshal(all)
	if err != nil {
		return err
	}
	return e.show(raw, func() error { return table(raw) })
}

func periodSet(e *env, args []string, action string) error {
	pos, err := e.parse(e.flags("period "+action), args, 1, 1)
	if err != nil {
		return err
	}
	c, err := e.api()
	if err != nil {
		return err
	}
	years, err := c.Do("GET", "/api/fiscal-years", nil, nil)
	if err != nil {
		return err
	}
	var id string
	var found int
	for _, y := range listOf(years, "fiscalYears", "years", "items") {
		raw, err := c.Do("GET", "/api/periods", url.Values{"year": {str(y, "id")}}, nil)
		if err != nil {
			return err
		}
		for _, p := range listOf(raw, "periods", "items") {
			if str(p, "name") == pos[0] || str(p, "id") == pos[0] {
				id = str(p, "id")
				found++
			}
		}
	}
	switch {
	case found == 0:
		return plain("no period named %s", pos[0])
	case found > 1:
		return plain("more than one period is named %s; give its id from period list", pos[0])
	}
	return e.call("POST", "/api/periods/"+url.PathEscape(id)+"/"+action, nil, map[string]any{}, nil)
}
