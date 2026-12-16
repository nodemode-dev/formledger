package snapshot

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

type module struct {
	auth *auth.Service
	busy *sync.Mutex
}

func Module(a *auth.Service) app.Module { return module{a, &sync.Mutex{}} }

func (module) ID() string { return "snapshot" }

type table struct {
	Name string `json:"name"`
	Rows int64  `json:"rows"`
}

type written struct {
	File   string  `json:"file"`
	Folder string  `json:"folder"`
	Path   string  `json:"path"`
	Tables []table `json:"tables"`
	Rows   int64   `json:"rows"`
}

func (m module) Mount(r *httpx.Router, d *app.Deps) error {
	r.HandleFunc("POST /api/snapshot", m.auth.Require(policy.SettingsManage, func(w http.ResponseWriter, req *http.Request, _ *policy.Principal) error {
		if !m.busy.TryLock() {
			return httpx.Fail(http.StatusConflict, "snapshot_busy", "A snapshot is being written. Try again in a moment.")
		}
		defer m.busy.Unlock()
		dir := filepath.Join(d.Config.DataDir, "snapshots")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		now := time.Now()
		loc, err := time.LoadLocation(TimeZone)
		if err != nil {
			loc = time.Local
		}
		name := "formledger-snapshot-" + now.In(loc).Format("2006-01-02-150405") + ".sqlite"
		res, err := Write(req.Context(), d.Store, filepath.Join(dir, name), Options{Now: now})
		if err != nil {
			return err
		}
		out := written{File: name, Folder: "snapshots", Path: res.Path, Tables: []table{}}
		for k, n := range res.Tables {
			out.Tables = append(out.Tables, table{k, n})
			out.Rows += n
		}
		sort.Slice(out.Tables, func(i, j int) bool { return out.Tables[i].Name < out.Tables[j].Name })
		httpx.JSON(w, http.StatusCreated, out)
		return nil
	}))
	r.HandleFunc("GET /api/snapshot/{file}", m.auth.Require(policy.SettingsManage, func(w http.ResponseWriter, req *http.Request, _ *policy.Principal) error {
		name := req.PathValue("file")
		if !snapshotName.MatchString(name) {
			return httpx.ErrNotFound
		}
		f, err := os.Open(filepath.Join(d.Config.DataDir, "snapshots", name))
		if err != nil {
			return httpx.ErrNotFound
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/vnd.sqlite3")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.Copy(w, f)
		return nil
	}))
	return nil
}

var snapshotName = regexp.MustCompile(`^formledger-snapshot-\d{4}-\d{2}-\d{2}-\d{6}\.sqlite$`)
