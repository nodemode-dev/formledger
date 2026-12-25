package cli

import (
	"encoding/json"
	"sort"
)

func settingsVerbs() []verb {
	return []verb{
		{"list", "", "show the company settings and what each is when nothing is set", settingsList},
		{"set", "KEY VALUE", "change one setting, for example instance.name \"Larkspur Lane Cafe\"; an empty VALUE (\"\") goes back to the usual one", settingsSet},
	}
}

func (e *env) settingsTable(raw json.RawMessage) error {
	var m struct {
		Settings map[string]string `json:"settings"`
		Defaults map[string]string `json:"defaults"`
	}
	if err := decode(raw, &m); err != nil {
		return err
	}
	keys := make([]string, 0, len(m.Settings))
	for k := range m.Settings {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var rows [][]string
	for _, k := range keys {
		rows = append(rows, []string{k, orText(m.Settings[k], "(not set)"), orText(m.Defaults[k], "(none)")})
	}
	return printTable(e.out, []string{"KEY", "VALUE", "USUAL"}, rows)
}

func settingsList(e *env, args []string) error {
	if _, err := e.parse(e.flags("settings list"), args, 0, 0); err != nil {
		return err
	}
	return e.call("GET", "/api/settings", nil, nil, e.settingsTable)
}

func settingsSet(e *env, args []string) error {
	pos, err := e.parse(e.flags("settings set"), args, 2, 2)
	if err != nil {
		return err
	}
	return e.call("PATCH", "/api/settings", nil, map[string]string{pos[0]: pos[1]}, e.settingsTable)
}
