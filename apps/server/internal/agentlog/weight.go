package agentlog

import (
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

var prices = map[string]float64{
	"sonnet": 6.40e-6,
	"opus":   19.20e-6,
	"haiku":  1.28e-6,
}

const defaultTier = "sonnet"

func priceFor(model string) float64 {
	for tier, p := range prices {
		if strings.Contains(model, tier) {
			return p
		}
	}
	return prices[defaultTier]
}

func Weight(u RequestUsage) float64 {
	request := spend.Request{
		At: u.At, Model: u.Model, Input: u.Input, CacheRead: u.CacheRead, Output: u.Output,
		CacheWrite5m: u.CacheCreate - u.CacheCreate1h, CacheWrite1h: u.CacheCreate1h,
	}
	return spend.Weight(request, spend.Multipliers.Scale(priceFor(u.Model)))
}
