package workflow

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"
)

type Effort string

const (
	EffortLow    Effort = "low"
	EffortMedium Effort = "medium"
	EffortHigh   Effort = "high"
	EffortMax    Effort = "max"
)

func AllEfforts() []Effort { return []Effort{EffortLow, EffortMedium, EffortHigh, EffortMax} }

func ParseEffort(s string) (Effort, error) {
	for _, e := range AllEfforts() {
		if string(e) == s {
			return e, nil
		}
	}
	return "", fmt.Errorf("unknown effort %q", s)
}

type AgentChoice struct {
	Model  string
	Effort option.Option[Effort]
}

func Compose(t Ticket) string {
	prompt := "/implement " + string(t.URL)
	if t.WorkedExampleBranch != "" {
		prompt += fmt.Sprintf(
			"\n\n## Worked example: %[1]s\n\nRead the diff:\n\n    git diff %[2]s...%[1]s",
			t.WorkedExampleBranch, repo.DefaultBaseBranch)
	}
	if t.LaunchContext != "" {
		prompt += "\n\n## Launch context\n\n" + t.LaunchContext
	}
	return prompt
}

func ComposeBase(t Ticket, baseBranch string, blockersMerged bool) string {
	note := fmt.Sprintf("\n\n## Base branch\n\nThis worktree was cut from `origin/%s`.", baseBranch)
	switch {
	case blockersMerged:
		note += " Every blocking ticket has merged, so its code is already on it. " +
			"Do not ask whether to stack or rebase."
	case len(t.BlockedBy) > 0 && baseBranch != repo.DefaultBaseBranch:
		note += " That is the blocking ticket's branch, so its code is already on it."
	}
	return note
}

type RedCheck struct {
	Name       string
	DetailsURL string
}

func ComposeFixCI(checks []RedCheck) string {
	var b strings.Builder
	b.WriteString("CI is failing on this branch. Fix the failing checks:\n\n")
	for _, c := range checks {
		fmt.Fprintf(&b, "- %s", c.Name)
		if c.DetailsURL != "" {
			fmt.Fprintf(&b, ": %s", c.DetailsURL)
		}
		b.WriteString("\n")
	}
	b.WriteString("\nReproduce each failure locally, fix its cause and commit.")
	return b.String()
}

func ComposeFixVerify(tail string) string {
	return fmt.Sprintf("The verify command failed on this branch's tip. Fix what it reports, "+
		"re-run it locally and commit. Its output ended:\n\n```\n%s\n```", strings.TrimRight(tail, "\n"))
}

const ciLogLines = 200

func ComposeCILog(check, log string) string {
	lines := strings.Split(strings.TrimRight(log, "\n"), "\n")
	lines = lines[max(0, len(lines)-ciLogLines):]
	return fmt.Sprintf("## Failed CI log: %s\n\nLast %d lines of the failed log:\n\n```\n%s\n```",
		check, ciLogLines, strings.Join(lines, "\n"))
}

func ComposeCILogUnavailable(check string) string {
	return fmt.Sprintf("## Failed CI log: %s\n\n"+
		"The failed log could not be retrieved. Treat the CI failure as unverified: you have not seen the log.", check)
}

func ComposeAsking(questionPath string) string {
	return fmt.Sprintf(
		"\n\n## Asking the owner\n\n"+
			"If you need a decision only the owner can make, write one question to %s and end your turn. "+
			"The owner's answer resumes this session. Do not ask what you can decide yourself.\n\n"+
			"Plain text is fine. You may instead write JSON: "+
			`{"text": "one-line summary", "items": [{"q": "...", "options": [{"label": "...", "detail": "...", `+
			`"rec": true, "pros": ["..."], "cons": ["..."], "note": "..."}]}]}. `+
			"Ask one question, or a few at most, never a whole grilling session. "+
			"On every option list, set \"rec\" on exactly one option: your recommendation.\n\n"+
			"If code from a blocking ticket is missing from your branch, start the question with %s "+
			"and name what is missing. Do not implement the blocker's work yourself.",
		questionPath, MissingDependencyMarker)
}

const RunIDPlaceholder = "<run id>"

func (in Input) Section() string {
	switch in.Kind {
	case InputMessage:
		return "## Message from the owner\n\n" + in.Message
	case InputReviewComments:
		s := "## Review comments\n\n"
		if note := strings.TrimSpace(in.Message); note != "" {
			s += note + "\n\n"
		}
		return s + "The comments are attached at `" + in.Attachment.UnwrapOr("") + "`."
	case InputCILog:
		return "## Failed CI\n\n" + in.CILog.UnwrapOr("")
	case InputConflict:
		c := in.Conflict.UnwrapOr(Conflict{})
		return fmt.Sprintf("## Merge conflict\n\nThe worktree is mid-merge. Conflicted paths:\n\n- %s",
			strings.Join(c.Paths, "\n- "))
	case InputNone:
	}
	return ""
}

func Hash(composed string) string {
	sum := sha256.Sum256([]byte(composed))
	return hex.EncodeToString(sum[:])
}
