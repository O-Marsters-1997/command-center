package claude

import (
	"fmt"
	"os"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func openLog(path string) (*os.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open claude log %s: %w", path, err)
	}
	return f, nil
}

func reading(r agentlog.Reading) spend.Reading {
	return spend.Reading{At: r.At, Window: r.Window, Utilization: r.Utilization, ResetsAt: r.ResetsAt}
}
