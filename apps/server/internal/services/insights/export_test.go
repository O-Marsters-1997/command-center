package insights

import "github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"

var (
	BuildKPIs    = buildKPIs
	BuildTiles   = buildTiles
	StageRanked  = stageRanked
	ParkViews    = parkViews
	HotspotViews = hotspotViews
)

func (p Params) ViewPath(v derive.View) string {
	return p.path(pagePath, func(n *Params) { n.View = v })
}

func (p Params) Span() string { return p.span() }
