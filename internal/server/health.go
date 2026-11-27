package server

import (
	"net/http"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/httpx"
)

type health struct{}

func (health) ID() string { return "health" }

type healthBody struct {
	Status  string `json:"status"`
	App     string `json:"app"`
	Version string `json:"version"`
}

func (health) Mount(r *httpx.Router, d *app.Deps) error {
	r.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, healthBody{Status: "ok", App: "formledger", Version: app.Version})
	})
	return nil
}
