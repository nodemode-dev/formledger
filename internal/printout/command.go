package printout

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

const Usage = "print KIND NUMBER [--out FILE] [--token-file FILE] [--plain], or print statement CUSTOMER [--from DATE] [--to DATE] [--plain]"

func Command(args []string, out io.Writer) error {
	var pos []string
	var file, tokenFile string
	q := url.Values{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			pos = append(pos, a)
			continue
		}
		k, v, has := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if k == "plain" && !has {
			q.Set("renderer", "plain")
			continue
		}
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
		case "from", "to":
			q.Set(k, v)
		default:
			return fmt.Errorf("unknown flag --%s", k)
		}
	}
	if len(pos) != 2 {
		return errors.New("usage: " + Usage)
	}
	if _, ok := kinds[pos[0]]; !ok && pos[0] != "statement" {
		names := make([]string, 0, len(kinds))
		for k := range kinds {
			names = append(names, k)
		}
		sort.Strings(names)
		return fmt.Errorf("KIND is one of: %s", strings.Join(names, ", "))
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
	req, err := http.NewRequest(http.MethodGet, base+"/api/print/"+pos[0]+"/"+url.PathEscape(pos[1])+".pdf?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 2 * time.Minute}).Do(req)
	if err != nil {
		return fmt.Errorf("the FormLedger server at %s does not answer", base)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("print %s %s answered %d: %s", pos[0], pos[1], resp.StatusCode, strings.TrimSpace(string(body)))
	}
	fmt.Fprintf(os.Stderr, "printed by the %s renderer\n", resp.Header.Get("X-FormLedger-Renderer"))
	if note, err := url.PathUnescape(resp.Header.Get("X-FormLedger-Renderer-Note")); err == nil && note != "" {
		fmt.Fprintln(os.Stderr, note)
	}
	if resp.Header.Get(companyHeader) == "missing" {
		fmt.Fprintln(os.Stderr, "the page names no company, because none is set; set it in the window under Preferences, Company, or with: formledger cli settings set instance.name \"YOUR COMPANY\"")
	}
	if file == "" {
		_, err = out.Write(body)
		return err
	}
	return os.WriteFile(file, body, 0o644)
}
