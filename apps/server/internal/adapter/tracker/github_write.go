package tracker

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/command"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"
)

var _ Tracker = (*githubSource)(nil)

func (s *githubSource) CreateIssue(ctx context.Context, issue NewIssue) (kernel.TicketURL, error) {
	nwo := repoOrDefault(issue.Repo, s.nwo())
	args := []string{"issue", "create", "-R", nwo, "--title", issue.Title, "--body", issue.Body}
	for _, label := range issue.Labels {
		if _, err := s.cli.Run(ctx, "", "label", "create", label, "-R", nwo); err != nil && !labelExists(err) {
			return "", fmt.Errorf("create label %s in %s: %w", label, nwo, err)
		}
		args = append(args, "--label", label)
	}
	out, err := s.cli.Run(ctx, "", args...)
	if err != nil {
		return "", fmt.Errorf("create issue in %s: %w", nwo, err)
	}
	url := lastLine(string(out))
	if !strings.HasPrefix(url, "https://") {
		return "", fmt.Errorf("create issue in %s: no url in %q", nwo, strings.TrimSpace(string(out)))
	}
	return kernel.TicketURL(url), nil
}

func (s *githubSource) AddBlockedBy(ctx context.Context, ticket, blocker kernel.TicketURL) error {
	nwo, number, err := parseIssueURL(ticket)
	if err != nil {
		return fmt.Errorf("add blocker to %s: %w", ticket, err)
	}
	blockerNWO, blockerNumber, err := parseIssueURL(blocker)
	if err != nil {
		return fmt.Errorf("add blocker %s: %w", blocker, err)
	}
	id, err := s.cli.Read(ctx, "", "api", fmt.Sprintf("repos/%s/issues/%d", blockerNWO, blockerNumber), "--jq", ".id")
	if err != nil {
		return fmt.Errorf("read id of %s: %w", blocker, err)
	}
	endpoint := fmt.Sprintf("repos/%s/issues/%d/dependencies/blocked_by", nwo, number)
	issueID := "issue_id=" + strings.TrimSpace(string(id))
	if _, err := s.cli.Run(ctx, "", "api", "-X", "POST", endpoint, "-F", issueID); err != nil {
		return fmt.Errorf("block %s by %s: %w", ticket, blocker, err)
	}
	return nil
}

func parseIssueURL(u kernel.TicketURL) (nwo string, number int, err error) {
	segments := strings.Split(strings.TrimPrefix(string(u), "https://github.com/"), "/")
	if len(segments) != 4 || segments[2] != "issues" {
		return "", 0, fmt.Errorf("%q is not a github issue url", u)
	}
	number, err = strconv.Atoi(segments[3])
	if err != nil {
		return "", 0, fmt.Errorf("%q has no issue number: %w", u, err)
	}
	return segments[0] + "/" + segments[1], number, nil
}

func repoOrDefault(r kernel.Repo, fallback string) string {
	if r == "" {
		return fallback
	}
	return string(r)
}

func labelExists(err error) bool {
	var cmdErr *command.Error
	return errors.As(err, &cmdErr) && strings.Contains(cmdErr.Stderr, "already exists")
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
