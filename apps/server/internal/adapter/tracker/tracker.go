package tracker

import (
	"context"
	"fmt"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"
)

type Kind string

const GitHub Kind = "github"

type Feature string

type Ticket struct {
	URL       string
	Number    int
	Title     string
	Body      string
	Status    string
	BlockedBy []string
}

type Source interface {
	Features(ctx context.Context) ([]Feature, error)
	Tickets(ctx context.Context, feature string) ([]Ticket, error)
}

type NewIssue struct {
	Repo   kernel.Repo
	Title  string
	Body   string
	Labels []string
}

type Tracker interface {
	Source
	CreateIssue(ctx context.Context, issue NewIssue) (kernel.TicketURL, error)
	AddBlockedBy(ctx context.Context, ticket, blocker kernel.TicketURL) error
}

func Resolve(cli gh.CLI) Resolver {
	return func(kind Kind, remote string) (Source, error) {
		switch kind {
		case GitHub:
			owner, repo, ok := ownerRepo(remote)
			if !ok {
				return nil, fmt.Errorf("tracker: cannot read owner/repo from %q", remote)
			}
			return &githubSource{owner: owner, repo: repo, cli: cli}, nil
		default:
			return nil, fmt.Errorf("tracker: no source for kind %q", kind)
		}
	}
}

func ownerRepo(remote string) (owner, repo string, ok bool) {
	segments := strings.Split(strings.Trim(remote, "/"), "/")
	if len(segments) < 2 {
		return "", "", false
	}
	owner, repo = segments[len(segments)-2], segments[len(segments)-1]
	if owner == "" || repo == "" {
		return "", "", false
	}
	return owner, repo, true
}

type Resolver func(kind Kind, remote string) (Source, error)

func ForRemote(resolve Resolver, kind Kind, remote string) (src Source, ok bool, err error) {
	if remote == "" {
		return nil, false, nil
	}
	src, err = resolve(kind, remote)
	if err != nil {
		return nil, false, fmt.Errorf("resolve tracker for %s: %w", remote, err)
	}
	return src, true, nil
}
