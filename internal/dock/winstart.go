package dock

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

type refusedError struct{ msg string }

func (e *refusedError) Error() string { return e.msg }

const refusal = "Windows starts this program through the command interpreter (cmd.exe), which would change or act on the text, so it " +
	"was not started. Pass long or special text through standard input or a file if the program supports it, or point " +
	"the setting at the program's .exe or node script so it starts without the command interpreter."

const (
	dp0Script = `"%(?:~dp0|dp0%)\\?([^"%\r\n]+?\.(?:js|cjs|mjs))"`
	dp0Exe    = `"%(?:~dp0|dp0%)\\?([^"%\r\n]+?\.exe)"`
	runnerRe  = `(?:"%_prog%"|(node|bun)(?:\.exe)?|"%(?:~dp0|dp0%)\\?(node|bun)\.exe")`
)

var (
	streamName  = regexp.MustCompile(`(?i)(?:::\$data)?[ .]*$`)
	shimScript  = regexp.MustCompile(`(?im)(?:^|&)[ \t]*@?` + runnerRe + `[ \t]+` + dp0Script + `[ \t]+%\*[ \t\r]*$`)
	shimExe     = regexp.MustCompile(`(?im)(?:^|&)[ \t]*@?` + dp0Exe + `[ \t]+%\*[ \t\r]*$`)
	shimSets    = regexp.MustCompile(`(?i)\bset[ \t]+"?([A-Za-z_]\w*)=`)
	shimProg    = regexp.MustCompile(`(?i)\bset[ \t]+"?_prog=([^"\r\n]*)`)
	progValue   = regexp.MustCompile(`(?i)^(?:%(?:~dp0|dp0%)\\?)?(node|bun)(?:\.exe)?$`)
	shimOwnVars = map[string]bool{"dp0": true, "_prog": true, "pathext": true, "node_path": true}
	cmdRefused  = regexp.MustCompile(`[&|<>^()!%"\x00-\x1f\x7f]`)
)

func envGet(env []string, name string) string {
	for i := len(env) - 1; i >= 0; i-- {
		if k, v, ok := strings.Cut(env[i], "="); ok && strings.EqualFold(k, name) {
			return v
		}
	}
	return ""
}

func spaced(word string) bool { return strings.ContainsAny(word, " \t") }

func plainName(path string) string {
	name := path
	if i := strings.LastIndexAny(path, `\/`); i >= 0 {
		name = path[i+1:]
	}
	return strings.ToLower(streamName.ReplaceAllString(name, ""))
}

func batchFile(path string) bool {
	name := plainName(path)
	return strings.HasSuffix(name, ".cmd") || strings.HasSuffix(name, ".bat")
}

func winDir(path string) string {
	if i := strings.LastIndexAny(path, `\/`); i >= 0 {
		return path[:i]
	}
	return "."
}

func beside(dir, rel string) string {
	parts := []string{dir}
	for _, part := range strings.Split(strings.ReplaceAll(rel, `\`, "/"), "/") {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return filepath.Join(parts...)
}

func isFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

func allSame(paths []string) bool {
	for _, p := range paths {
		if p != paths[0] {
			return false
		}
	}
	return true
}

func shimRunner(text string, named []string) string {
	stems := map[string]bool{}
	viaProg := false
	for _, word := range named {
		if word == "" {
			viaProg = true
		} else {
			stems[strings.ToLower(word)] = true
		}
	}
	if viaProg {
		for _, m := range shimProg.FindAllStringSubmatch(text, -1) {
			hit := progValue.FindStringSubmatch(strings.TrimSpace(m[1]))
			if hit == nil {
				return ""
			}
			stems[strings.ToLower(hit[1])] = true
		}
	}
	if len(stems) != 1 {
		return ""
	}
	for stem := range stems {
		return stem
	}
	return ""
}

func runnerOnPath(runner string, env []string) string {
	for _, d := range filepath.SplitList(envGet(env, "PATH")) {
		if d = strings.Trim(d, `" `); d != "" {
			if c := filepath.Join(d, runner+".exe"); isFile(c) {
				return c
			}
		}
	}
	return ""
}

func shimTarget(shim string, env []string) []string {
	f, err := os.Open(shim)
	if err != nil {
		return nil
	}
	buf := make([]byte, 65536)
	n, _ := io.ReadFull(f, buf)
	_ = f.Close()
	text := strings.ToValidUTF8(string(buf[:n]), "�")
	for _, m := range shimSets.FindAllStringSubmatch(text, -1) {
		if !shimOwnVars[strings.ToLower(m[1])] {
			return nil
		}
	}
	dir := winDir(shim)
	var scripts, named, exes []string
	for _, m := range shimScript.FindAllStringSubmatch(text, -1) {
		scripts = append(scripts, beside(dir, m[3]))
		named = append(named, m[1]+m[2])
	}
	for _, m := range shimExe.FindAllStringSubmatch(text, -1) {
		exes = append(exes, beside(dir, m[1]))
	}
	if len(scripts) > 0 && len(exes) == 0 && allSame(scripts) && isFile(scripts[0]) {
		runner := shimRunner(text, named)
		if runner == "" {
			return nil
		}
		found := filepath.Join(dir, runner+".exe")
		if !isFile(found) {
			found = runnerOnPath(runner, env)
		}
		if found == "" {
			return nil
		}
		return []string{found, scripts[0]}
	}
	if len(exes) > 0 && len(scripts) == 0 && allSame(exes) && isFile(exes[0]) {
		if name := plainName(exes[0]); name != "node.exe" && name != "bun.exe" {
			return []string{exes[0]}
		}
	}
	return nil
}

func cmdSafe(words []string) error {
	for i, word := range words {
		if cmdRefused.MatchString(word) {
			what := "A word for this program"
			if i == 0 {
				what = "The path of this program"
			}
			return &refusedError{what + " has one of & | < > ^ ( ) ! % \" or a control character. " + refusal}
		}
	}
	if len(words) == 0 || !spaced(words[0]) {
		return nil
	}
	bad := strings.Contains(words[0], "@")
	for _, word := range words[1:] {
		bad = bad || word == "" || spaced(word)
	}
	if bad {
		return &refusedError{"The path of this program has a space, and the command interpreter would drop its quotes when an " +
			"@ is in it or another word has a space or is empty. " + refusal}
	}
	return nil
}

func startArgv(words, env []string) ([]string, error) {
	return startWords(words, env, runtime.GOOS == "windows")
}

func startWords(words, env []string, windows bool) ([]string, error) {
	if !windows || len(words) == 0 || !batchFile(words[0]) {
		return words, nil
	}
	if direct := shimTarget(words[0], env); direct != nil && !batchFile(direct[0]) {
		return append(direct, words[1:]...), nil
	}
	if err := cmdSafe(words); err != nil {
		shorter := make([]string, len(words))
		changed := false
		for i, w := range words {
			shorter[i] = w
			if spaced(w) {
				shorter[i] = shortName(w)
				changed = changed || shorter[i] != w
			}
		}
		if !changed {
			return nil, err
		}
		if err := cmdSafe(shorter); err != nil {
			return nil, err
		}
		words = shorter
	}
	comspec := strings.Trim(strings.TrimSpace(envGet(env, "COMSPEC")), `"`)
	if comspec == "" {
		comspec = "cmd.exe"
	}
	return append([]string{comspec, "/c"}, words...), nil
}
