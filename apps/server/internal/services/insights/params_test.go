package insights_test

import (
	"net/url"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
)

func TestParseParams(t *testing.T) {
	t.Parallel()

	t.Run("an empty query takes the defaults", func(t *testing.T) {
		t.Parallel()
		got := insights.ParseParams(url.Values{})
		if got.Range != derive.Range30d || got.Metric != derive.MetricTokens || got.View != derive.ViewTicket {
			t.Errorf("ParseParams({}) = %v %v %v, want 30d tokens ticket", got.Range, got.Metric, got.View)
		}
	})

	t.Run("unknown values fall back", func(t *testing.T) {
		t.Parallel()
		got := insights.ParseParams(url.Values{"range": {"1y"}, "metric": {"vibes"}, "view": {"pie"}})
		if got.Range != derive.Range30d || got.Metric != derive.MetricTokens || got.View != derive.ViewTicket {
			t.Errorf("ParseParams(unknown) = %v %v %v, want the defaults", got.Range, got.Metric, got.View)
		}
	})

	t.Run("a path keeps every choice that is not a default", func(t *testing.T) {
		t.Parallel()
		q := url.Values{"range": {"7d"}, "metric": {"wall"}, "view": {"week"}, "repo": {"cc"}, "feature": {"f"}}
		p := insights.ParseParams(q)
		want := "/insights?feature=f&metric=wall&range=7d&repo=cc&view=week"
		if got := p.ViewPath(derive.ViewWeek); got != want {
			t.Errorf("ViewPath(week) = %q, want %q", got, want)
		}
		if got, want := p.Span(), "the last 7 days"; got != want {
			t.Errorf("Span() = %q, want %q", got, want)
		}
	})

	t.Run("all time round-trips through the path", func(t *testing.T) {
		t.Parallel()
		p := insights.ParseParams(url.Values{"range": {"all"}})
		if p.Range != derive.RangeAll || p.Span() != "all time" {
			t.Errorf("ParseParams(all) = %v %q, want all, all time", p.Range, p.Span())
		}
		if got, want := p.ViewPath(derive.ViewTicket), "/insights?range=all"; got != want {
			t.Errorf("ViewPath = %q, want %q", got, want)
		}
	})
}
