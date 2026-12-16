package transcripts

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"
)

type RawFilter struct {
	Type  string `json:"type"`
	Query string `json:"query"`
}

type RawLog struct {
	Filter RawFilter          `json:"filter"`
	Types  []string           `json:"types"`
	Lines  []agentlog.RawLine `json:"lines"`
	Total  int                `json:"total"`
}

func ReadRaw(path string, filter RawFilter) (RawLog, error) {
	if path == "" {
		return RawLog{Filter: filter}, nil
	}
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return RawLog{Filter: filter}, nil
	}
	if err != nil {
		return RawLog{}, fmt.Errorf("open log %s: %w", path, err)
	}
	lines, err := agentlog.ParseRaw(f)
	if err = errors.Join(err, f.Close()); err != nil {
		return RawLog{}, fmt.Errorf("parse log %s: %w", path, err)
	}
	return filterRaw(lines, filter), nil
}

func filterRaw(lines []agentlog.RawLine, filter RawFilter) RawLog {
	log := RawLog{Filter: filter, Total: len(lines)}
	query := strings.ToLower(filter.Query)
	for _, line := range lines {
		if !slices.Contains(log.Types, line.Type) {
			log.Types = append(log.Types, line.Type)
		}
		if filter.Type != "" && line.Type != filter.Type {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(line.Tool+"\n"+line.Summary+"\n"+line.JSON), query) {
			continue
		}
		log.Lines = append(log.Lines, line)
	}
	slices.Sort(log.Types)
	return log
}
