package web

import (
	"context"
	"net/http"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

const (
	buildAheadTTL = 5 * time.Minute
	revDisplayLen = 7
)

type buildSource struct {
	rev     string
	repo    string
	aheadOf func(ctx context.Context, repo, rev string) (bool, error)
	mu      sync.Mutex
	ahead   bool
	fetched time.Time
}

func readBuild() (rev, repo string) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "", ""
	}
	for _, kv := range info.Settings {
		if kv.Key == "vcs.revision" {
			rev = kv.Value
		}
	}
	return rev, strings.TrimPrefix(info.Main.Path, "github.com/")
}

func (b *buildSource) mainAhead(ctx context.Context, now time.Time) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.fetched.IsZero() && now.Sub(b.fetched) < buildAheadTTL {
		return b.ahead, nil
	}
	ahead, err := b.aheadOf(ctx, b.repo, b.rev)
	if err != nil {
		return false, err
	}
	b.ahead, b.fetched = ahead, now
	return ahead, nil
}

type buildView struct {
	Rev   string `json:"rev"`
	Ahead bool   `json:"ahead"`
}

func (s *Server) handleBuild(w http.ResponseWriter, r *http.Request) error {
	b := &s.build
	if b.rev == "" {
		return respondView(w, r, "build", buildView{})
	}
	ahead, err := b.mainAhead(r.Context(), s.clock.Now())
	if err != nil {
		s.logger.WarnContext(r.Context(), "compare build with main", "err", err)
	}
	return respondView(w, r, "build", buildView{Rev: b.rev[:min(revDisplayLen, len(b.rev))], Ahead: ahead})
}
