package transcripts

import (
	"log/slog"
	"net/http"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
)

type Deps struct {
	Reconcile *reconcile.Module
	Logger    *slog.Logger
}

type Module struct {
	rec    *reconcile.Module
	logger *slog.Logger
}

func Build(deps Deps) *Module {
	return &Module{rec: deps.Reconcile, logger: deps.Logger}
}

func New(rec *reconcile.Module, logger *slog.Logger) *Module {
	return Build(Deps{Reconcile: rec, Logger: logger})
}

func (m *Module) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/ticket/{ticket}/log", handlers.Handle(m.logger, m.serveLog))
}
