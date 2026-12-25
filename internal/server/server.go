package server

import (
	"context"
	"io/fs"
	"log/slog"

	"github.com/nodemode-ai/formledger/internal/agent"
	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/auditapi"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/billing"
	"github.com/nodemode-ai/formledger/internal/coa"
	"github.com/nodemode-ai/formledger/internal/config"
	"github.com/nodemode-ai/formledger/internal/customers"
	"github.com/nodemode-ai/formledger/internal/delivery"
	"github.com/nodemode-ai/formledger/internal/dock"
	"github.com/nodemode-ai/formledger/internal/export"
	"github.com/nodemode-ai/formledger/internal/fiscal"
	"github.com/nodemode-ai/formledger/internal/formsecrets"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/invoicing"
	"github.com/nodemode-ai/formledger/internal/items"
	"github.com/nodemode-ai/formledger/internal/journal"
	"github.com/nodemode-ai/formledger/internal/payables"
	"github.com/nodemode-ai/formledger/internal/payments"
	"github.com/nodemode-ai/formledger/internal/paymentsmade"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/printout"
	"github.com/nodemode-ai/formledger/internal/providers"
	"github.com/nodemode-ai/formledger/internal/purchase"
	"github.com/nodemode-ai/formledger/internal/purchaseflow"
	"github.com/nodemode-ai/formledger/internal/receivables"
	"github.com/nodemode-ai/formledger/internal/reports"
	"github.com/nodemode-ai/formledger/internal/sales"
	"github.com/nodemode-ai/formledger/internal/salesflow"
	"github.com/nodemode-ai/formledger/internal/settingsapi"
	"github.com/nodemode-ai/formledger/internal/snapshot"
	"github.com/nodemode-ai/formledger/internal/static"
	"github.com/nodemode-ai/formledger/internal/stock"
	"github.com/nodemode-ai/formledger/internal/store"
	"github.com/nodemode-ai/formledger/internal/suppliers"
	"github.com/nodemode-ai/formledger/internal/taxrates"
	"github.com/nodemode-ai/formledger/internal/templates"
)

type Server struct {
	Deps    *app.Deps
	Modules []app.Module
}

func Build(ctx context.Context, cfg config.Config, log *slog.Logger, st *store.Store, dist fs.FS, instanceID string, keys *formsecrets.Store, keyErr error) (*Server, error) {
	s := &Server{}
	s.Deps = &app.Deps{
		Config: cfg, Store: st, Log: log, Dist: dist, InstanceID: instanceID,
	}
	accounts := auth.New(st, log)
	accounts.SetDesktopKey(cfg.DesktopKey)
	accounts.SetLocalOnly(httpx.LoopbackHost(cfg.Addr))
	s.Deps.Middleware = append(s.Deps.Middleware, httpx.SameOrigin, accounts.Middleware)
	s.Modules = []app.Module{
		health{},
		accounts.Module(),
		agent.Module(accounts),
		auditapi.Module(accounts.Audit(), accounts),
		billing.Module(st, accounts),
		coa.Module(st, accounts),
		customers.Module(st, accounts),
		delivery.Module(st, accounts),
		dock.Module(accounts),
		export.Module(),
		printout.Module(),
		fiscal.Module(accounts),
		invoicing.Module(st, accounts),
		items.Module(accounts),
		journal.Module(accounts),
		payments.Module(accounts),
		payables.Module(accounts),
		paymentsmade.Module(accounts),
		posting.Module(st, accounts),
		providers.Module(providers.New(keys, keyErr), accounts),
		purchase.Module(accounts),
		purchaseflow.Module(st, accounts),
		receivables.Module(accounts),
		reports.Module(accounts),
		sales.Module(accounts),
		salesflow.Module(st, accounts),
		settingsapi.Module(st, accounts),
		snapshot.Module(accounts),
		stock.Module(st, accounts),
		suppliers.Module(st, accounts),
		taxrates.Module(accounts),
		templates.Module(accounts),
		static.Module(nil),
	}
	return s, nil
}

func (s *Server) Run(ctx context.Context) error {
	return app.Run(ctx, s.Deps, s.Modules)
}
