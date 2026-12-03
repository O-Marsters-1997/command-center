package transcripts

import (
	"log/slog"

	"github.com/O-Marsters-1997/command-center/internal/services/reconcile"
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
