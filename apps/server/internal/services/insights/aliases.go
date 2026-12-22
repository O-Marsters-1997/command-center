package insights

import "github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"

type (
	TicketReport = derive.TicketReport
	RunFact      = derive.RunFact
	Stage        = derive.Stage
)

const (
	MetricPct    = derive.MetricPct
	MetricWall   = derive.MetricWall
	MetricTokens = derive.MetricTokens
)
