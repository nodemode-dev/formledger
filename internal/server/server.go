package server

import (
	"context"
	"io/fs"
	"log/slog"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/auditapi"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/coa"
	"github.com/nodemode-ai/formledger/internal/config"
	"github.com/nodemode-ai/formledger/internal/fiscal"
	"github.com/nodemode-ai/formledger/internal/journal"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/reports"
	"github.com/nodemode-ai/formledger/internal/static"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Server struct {
	Deps    *app.Deps
	Modules []app.Module
}

func Build(ctx context.Context, cfg config.Config, log *slog.Logger, st *store.Store, dist fs.FS, instanceID string) (*Server, error) {
	s := &Server{}
	s.Deps = &app.Deps{
		Config: cfg, Store: st, Log: log, Dist: dist, InstanceID: instanceID,
	}
	accounts := auth.New(st, log)
	accounts.SetDesktopKey(cfg.DesktopKey)
	s.Deps.Middleware = append(s.Deps.Middleware, accounts.Middleware)
	s.Modules = []app.Module{
		health{},
		accounts.Module(),
		auditapi.Module(accounts.Audit(), accounts),
		coa.Module(st, accounts),
		fiscal.Module(accounts),
		journal.Module(accounts),
		posting.Module(st, accounts),
		reports.Module(accounts),
		static.Module(nil),
	}
	return s, nil
}

func (s *Server) Run(ctx context.Context) error {
	return app.Run(ctx, s.Deps, s.Modules)
}
