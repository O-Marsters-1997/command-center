package git

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/command"
)

const duTimeout = 2 * time.Minute

type DiskUsage interface {
	Bytes(ctx context.Context, path string) (int64, error)
}

type Du struct{}

func (Du) Bytes(ctx context.Context, path string) (int64, error) {
	out, err := command.OutputWithin(ctx, duTimeout, path, "du", "-sk", ".")
	if err != nil {
		return 0, fmt.Errorf("measure %s: %w", path, err)
	}
	kib, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\t")
	n, err := strconv.ParseInt(kib, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse du output %q: %w", out, err)
	}
	return n * 1024, nil
}
