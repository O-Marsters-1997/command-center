package insights

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

type Deps struct {
	Store  Store
	Scoper Scoper
	Clock  Clock
	Logger *slog.Logger
}

type Module struct {
	service *Service
	deps    Deps
}

func Build(deps Deps) *Module {
	return &Module{service: NewService(deps.Store, deps.Clock), deps: deps}
}

func New(pool *pgxpool.Pool, scoper Scoper, clock Clock, logger *slog.Logger) *Module {
	return Build(Deps{Store: store.New(pool), Scoper: scoper, Clock: clock, Logger: logger})
}

func (m *Module) Ticket(ctx context.Context, ticketURL string, week spend.Factor) (derive.TicketReport, error) {
	facts, err := m.deps.Store.TicketFacts(ctx, ticketURL)
	if err != nil {
		return derive.TicketReport{}, fmt.Errorf("load ticket facts: %w", err)
	}
	return derive.DeriveTicket(facts, week), nil
}

func (m *Module) TicketChart(ctx context.Context, ticketURL string) (TicketChartWire, error) {
	report, err := m.Ticket(ctx, ticketURL, spend.Factor{})
	if err != nil {
		return TicketChartWire{}, err
	}
	var wire TicketChartWire
	wire.Steps = slices.Grow(wire.Steps, len(report.Cumulative))
	for _, step := range report.Cumulative {
		wire.Steps = append(wire.Steps, struct {
			At     string `json:"at"`
			Tokens int64  `json:"tokens"`
		}{At: step.At.UTC().Format(time.RFC3339), Tokens: step.Tokens})
	}
	return wire, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	log := m.deps.Logger
	mux.Handle("GET /api/insights", handlers.Serve(log, decodeParams, m.page, writeView))
	mux.Handle("GET /api/insights/chart", handlers.Serve(log, decodeParams, m.costChart, writeJSON))
	mux.Handle("GET /api/insights/spend", handlers.Serve(log, decodeParams, m.spendChart, writeJSON))
	mux.Handle("GET /api/insights/rework", handlers.Serve(log, decodeParams, m.reworkChart, writeJSON))
	mux.Handle("GET /api/s/{owner}/{name}/{n}/insights/chart", handlers.Serve(log, decodeTicket, m.TicketChart, writeJSON))
}

func decodeParams(r *http.Request) (Params, error) { return ParseParams(r.URL.Query()), nil }

func decodeTicket(r *http.Request) (string, error) {
	return "https://github.com/" + r.PathValue("owner") + "/" + r.PathValue("name") + "/issues/" + r.PathValue("n"), nil
}

func writeView[T any](w http.ResponseWriter, r *http.Request, v T) error {
	if err := handlers.WriteView(w, r, v); err != nil {
		return fmt.Errorf("write insights view: %w", err)
	}
	return nil
}

func writeJSON[T any](w http.ResponseWriter, _ *http.Request, v T) error {
	if err := handlers.WriteJSON(w, v); err != nil {
		return fmt.Errorf("write insights json: %w", err)
	}
	return nil
}

func (m *Module) scope(ctx context.Context, p Params) (Scope, error) {
	sc, err := m.deps.Scoper.Scope(ctx, localNow(m.deps.Clock), p.Repo, p.Feature)
	if err != nil {
		return Scope{}, fmt.Errorf("load scope: %w", err)
	}
	return sc, nil
}

func (m *Module) page(ctx context.Context, p Params) (Page, error) {
	sc, err := m.scope(ctx, p)
	if err != nil {
		return Page{}, err
	}
	return m.service.Page(ctx, sc, p)
}

func (m *Module) costChart(ctx context.Context, p Params) (ChartWire, error) {
	sc, err := m.scope(ctx, p)
	if err != nil {
		return ChartWire{}, err
	}
	return m.service.CostChart(ctx, sc, p)
}

func (m *Module) spendChart(ctx context.Context, p Params) (SpendWire, error) {
	sc, err := m.scope(ctx, p)
	if err != nil {
		return SpendWire{}, err
	}
	return m.service.SpendChart(ctx, sc, p)
}

func (m *Module) reworkChart(ctx context.Context, p Params) (ReworkWire, error) {
	sc, err := m.scope(ctx, p)
	if err != nil {
		return ReworkWire{}, err
	}
	return m.service.ReworkChart(ctx, sc, p)
}
