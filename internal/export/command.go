package export

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

const Usage = "NAME [--out FILE] [--token-file FILE] [--PARAM VALUE]..."

func Command(args []string, out io.Writer) error {
	var name, file, tokenFile string
	q := url.Values{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			if name != "" {
				return errors.New("name only one export")
			}
			name = a
			continue
		}
		k, v, has := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if !has {
			if i+1 >= len(args) {
				return fmt.Errorf("--%s needs a value", k)
			}
			i++
			v = args[i]
		}
		switch k {
		case "out":
			file = v
		case "token-file":
			tokenFile = v
		default:
			q.Set(k, v)
		}
	}
	if _, ok := specs[name]; !ok {
		names := Names()
		sort.Strings(names)
		return fmt.Errorf("name one of: %s", strings.Join(names, ", "))
	}
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("FORMLEDGER_URL")), "/")
	if base == "" {
		base = "http://127.0.0.1:8340"
	}
	token := strings.TrimSpace(os.Getenv("FORMLEDGER_TOKEN"))
	if tokenFile != "" {
		b, err := os.ReadFile(tokenFile)
		if err != nil {
			return fmt.Errorf("cannot read the token file %s: %v", tokenFile, err)
		}
		token = strings.TrimSpace(string(b))
	}
	if token == "" {
		return errors.New("no app token: set FORMLEDGER_TOKEN or pass --token-file")
	}
	u := base + "/api/export/" + name + ".csv"
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return fmt.Errorf("the FormLedger server at %s does not answer", base)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("export %s answered %d: %s", name, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if file == "" {
		_, err = out.Write(body)
		return err
	}
	return os.WriteFile(file, body, 0o644)
}
