package agentlog

import "github.com/O-Marsters-1997/command-center/apps/server/internal/spend"

func Weight(u RequestUsage) float64 {
	return spend.WeightOf(spend.Request{
		At: u.At, Model: u.Model, Input: u.Input, CacheRead: u.CacheRead, Output: u.Output,
		CacheWrite5m: u.CacheCreate - u.CacheCreate1h, CacheWrite1h: u.CacheCreate1h,
	})
}
