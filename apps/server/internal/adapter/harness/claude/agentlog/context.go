package agentlog

import (
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

type ContextUse = harness.ContextUse

var contextWindows = map[string]int64{
	"sonnet": 200_000,
	"opus":   200_000,
	"haiku":  200_000,
}

func ContextWindow(model string) int64 {
	for tier, window := range contextWindows {
		if strings.Contains(model, tier) {
			return window
		}
	}
	return 0
}

func LastContext(requests []RequestUsage) option.Option[ContextUse] {
	if len(requests) == 0 {
		return option.None[ContextUse]()
	}
	last := requests[0]
	for _, r := range requests[1:] {
		if r.At.After(last.At) {
			last = r
		}
	}
	window := ContextWindow(last.Model)
	if window == 0 {
		return option.None[ContextUse]()
	}
	return option.Some(ContextUse{Used: last.Input + last.CacheRead + last.CacheCreate, Window: window})
}
