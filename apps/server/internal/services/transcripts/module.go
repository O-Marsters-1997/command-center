package transcripts

import (
	"log/slog"
	"net/http"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
)

type Deps struct {
	Reconcile *reconcile.Module
	Logs      harness.Logs
	Logger    *slog.Logger
}

type Module struct {
	rec    *reconcile.Module
	logs   harness.Logs
	logger *slog.Logger
}

func Build(deps Deps) *Module {
	return &Module{rec: deps.Reconcile, logs: deps.Logs, logger: deps.Logger}
}

func New(rec *reconcile.Module, logs harness.Logs, logger *slog.Logger) *Module {
	return Build(Deps{Reconcile: rec, Logs: logs, Logger: logger})
}

func (m *Module) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/ticket/{ticket}/log", handlers.Handle(m.logger, m.serveLog))
}
