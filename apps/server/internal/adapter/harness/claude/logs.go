package claude

import (
	"errors"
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

func (Logs) Run(path string) (harness.Run, error) {
	return readLog(path, agentlog.Parse)
}

func (Logs) Raw(path string) ([]harness.RawLine, error) {
	return readLog(path, agentlog.ParseRaw)
}

func (Logs) Tail() harness.LineReader { return &agentlog.Tail{} }

func (Logs) LastContext(requests []harness.RequestUsage) option.Option[harness.ContextUse] {
	return agentlog.LastContext(requests)
}

func readLog[T any](path string, parse func(io.Reader) (T, error)) (T, error) {
	var zero T
	f, err := openLog(path)
	if err != nil {
		return zero, err
	}
	out, err := parse(f)
	if closeErr := f.Close(); closeErr != nil {
		err = errors.Join(err, fmt.Errorf("close claude log: %w", closeErr))
	}
	if err != nil {
		return zero, fmt.Errorf("parse claude log: %w", err)
	}
	return out, nil
}
