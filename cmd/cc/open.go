package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/config"
	"github.com/O-Marsters-1997/command-center/internal/loop"
	reposvc "github.com/O-Marsters-1997/command-center/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/internal/store"
)

func openSubcmd(ctx context.Context, _ *slog.Logger, configPath string, env config.Env, _ []string) error {
	return open(ctx, configPath, env, os.Stdout, os.Stderr)
}

func open(ctx context.Context, configPath string, env config.Env, stdout, stderr io.Writer) error {
	cfg, err := config.Load(configPath, env)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}
	repos, err := trackedRepos(ctx, cfg.DatabaseURL)
	if err != nil {
		if _, werr := fmt.Fprintf(stderr, "cc open: cannot read tracked repos: %v\n", err); werr != nil {
			return fmt.Errorf("print warning: %w", werr)
		}
	}

	target := fmt.Sprintf("http://127.0.0.1:%d/", cfg.Port)
	known := make([]reposvc.Repo, len(repos))
	for i, r := range repos {
		known[i] = reposvc.Repo{Name: r.Name, Remote: r.Remote}
	}
	if name, ok := loop.RepoNameForDir(ctx, dir, known); ok {
		owner, repo, _ := strings.Cut(name, "/")
		target += "repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo)
	} else {
		_, err := fmt.Fprintln(stderr, "cc open: no tracked repo matches this directory; falling back to the home page")
		if err != nil {
			return fmt.Errorf("print warning: %w", err)
		}
	}

	listening, err := daemonListening(cfg.Port)
	if err != nil {
		return fmt.Errorf("probe daemon on port %d: %w", cfg.Port, err)
	}
	if !listening {
		if _, err := fmt.Fprintf(stderr, "cc open: no daemon listening on port %d\n", cfg.Port); err != nil {
			return fmt.Errorf("print warning: %w", err)
		}
		if _, err := fmt.Fprintln(stdout, target); err != nil {
			return fmt.Errorf("print target: %w", err)
		}
		return nil
	}

	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	if err := exec.CommandContext(ctx, opener, target).Run(); err != nil {
		return fmt.Errorf("run %s %s: %w", opener, target, err)
	}
	return nil
}

func trackedRepos(ctx context.Context, databaseURL string) (_ []store.Repo, err error) {
	st, err := store.OpenStore(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	defer func() { err = errors.Join(err, st.Close()) }()
	repos, err := st.Repos(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tracked repos: %w", err)
	}
	return repos, nil
}

func daemonListening(port int) (bool, error) {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 200*time.Millisecond)
	if err != nil {
		return false, nil
	}
	if err := conn.Close(); err != nil {
		return true, fmt.Errorf("close daemon probe: %w", err)
	}
	return true, nil
}
