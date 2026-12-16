package insights

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
)

const (
	pagePath   = "/insights"
	chartPath  = "/api/insights/chart"
	spendPath  = "/api/insights/spend"
	reworkPath = "/api/insights/rework"
)

var (
	ranges        = []derive.Range{derive.Range7d, derive.Range30d, derive.Range90d, derive.RangeAll}
	reworkMetrics = []derive.ReworkMetric{derive.ReworkGreen, derive.ReworkConflicted, derive.ReworkPushes}
	costMetrics   = []derive.Metric{
		derive.MetricSpend, derive.MetricTokens, derive.MetricPct, derive.MetricWall, derive.MetricTools,
	}
)

type Params struct {
	Range   derive.Range        `json:"range"`
	Metric  derive.Metric       `json:"metric"`
	Rework  derive.ReworkMetric `json:"rework"`
	View    derive.View         `json:"view"`
	Repo    string              `json:"repo"`
	Feature string              `json:"feature"`
}

func ParseParams(q url.Values) Params {
	rng, err := derive.ParseRange(q.Get("range"))
	if err != nil {
		rng = derive.Range30d
	}
	metric := derive.Metric(q.Get("metric"))
	if !slices.Contains(costMetrics, metric) {
		metric = derive.MetricTokens
	}
	rework := derive.ReworkMetric(q.Get("rework"))
	if !slices.Contains(reworkMetrics, rework) {
		rework = derive.ReworkGreen
	}
	view := derive.ViewTicket
	if q.Get("view") == string(derive.ViewWeek) {
		view = derive.ViewWeek
	}
	return Params{
		Range: rng, Metric: metric, Rework: rework, View: view,
		Repo: q.Get("repo"), Feature: q.Get("feature"),
	}
}

func (p Params) span() string {
	if p.Range == derive.RangeAll {
		return "all time"
	}
	days, _ := strconv.Atoi(strings.TrimSuffix(string(p.Range), "d"))
	return fmt.Sprintf("the last %d days", days)
}

func (p Params) query() url.Values {
	q := url.Values{}
	set := func(key, value, fallback string) {
		if value != "" && value != fallback {
			q.Set(key, value)
		}
	}
	set("repo", p.Repo, "")
	set("feature", p.Feature, "")
	set("range", string(p.Range), string(derive.Range30d))
	set("metric", string(p.Metric), string(derive.MetricTokens))
	set("rework", string(p.Rework), string(derive.ReworkGreen))
	set("view", string(p.View), string(derive.ViewTicket))
	return q
}

func (p Params) path(base string, edit func(*Params)) string {
	edit(&p)
	if query := p.query().Encode(); query != "" {
		return base + "?" + query
	}
	return base
}
