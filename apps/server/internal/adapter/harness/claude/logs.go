package claude

import (
	"fmt"
	"io"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

type Logs struct{}

var _ harness.Logs = Logs{}

func (Logs) Metrics(path string) (harness.RunMetrics, error) {
	m, err := agentlog.ParseMetrics(path)
	if err != nil {
		return harness.RunMetrics{}, fmt.Errorf("parse claude metrics: %w", err)
	}
	return m, nil
}

func (Logs) Run(r io.Reader) (harness.Run, error) {
	run, err := agentlog.Parse(r)
	if err != nil {
		return harness.Run{}, fmt.Errorf("parse claude log: %w", err)
	}
	return run, nil
}

func (Logs) Raw(r io.Reader) ([]harness.RawLine, error) {
	lines, err := agentlog.ParseRaw(r)
	if err != nil {
		return nil, fmt.Errorf("parse claude raw log: %w", err)
	}
	return lines, nil
}

func (Logs) Tail() harness.LineReader { return &agentlog.Tail{} }

func (Logs) LastContext(requests []harness.RequestUsage) option.Option[harness.ContextUse] {
	return agentlog.LastContext(requests)
}
