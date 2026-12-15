package loop

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/treepad"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func (l *Loop) applyAbortIntents(ctx context.Context, snap derive.Snapshot, obs derive.Observation) error {
	return l.eachIntentEntry(ctx, snap, derive.VerbAbort, func(_ derive.Intent, e derive.Entry) (handled, error) {
		return l.abortOne(ctx, e, obs)
	})
}

func (l *Loop) abortOne(ctx context.Context, e derive.Entry, obs derive.Observation) (handled, error) {
	ticket := e.Ticket
	url := string(ticket.URL)
	worktreePath, refusal := idleWorktreeFor(ticket, obs)
	if refusal != "" {
		return l.refuse(ctx, url, reconcile.EventMergeAbortFailed, refusal)
	}
	if err := git.MergeAbort(ctx, worktreePath); err != nil {
		return l.refuse(ctx, url, reconcile.EventMergeAbortFailed, err.Error())
	}

	delete(obs.MidMerge, ticket.Ref())
	baseTip := obs.BranchTips[derive.BranchRef{Repo: ticket.Repo, Branch: e.Unlock.BaseBranch}]
	detail := fmt.Sprintf("%s %s aborted", obs.BranchTips[ticket.Ref()], baseTip)
	return succeeded, l.event(ctx, url, reconcile.EventMergeAborted, detail)
}

func idleWorktreeFor(ticket derive.Ticket, obs derive.Observation) (worktreePath, refusal string) {
	worktreePath, ok := obs.Worktrees[ticket.Ref()]
	if !ok {
		return "", fmt.Sprintf("no worktree for %s", ticket.Branch)
	}
	if obs.Runs[ticket.URL].Alive {
		return "", fmt.Sprintf("a run is alive in %s", worktreePath)
	}
	return worktreePath, ""
}

func (l *Loop) applyFollowUpIntents(
	ctx context.Context, snap derive.Snapshot, t *tick, byURL map[derive.TicketURL]reconcile.Ticket,
) error {
	return l.eachIntentEntry(ctx, snap, derive.VerbFollowUp, func(intent derive.Intent, e derive.Entry) (handled, error) {
		ticket, ok := byURL[e.Ticket.URL]
		if !ok {
			return failedWith(untrackedTicket), nil
		}
		picked := reconcile.DecodeFollowUpPayload(intent.Payload)
		return l.followUpOne(ctx, snap, t, ticket, picked, derive.CauseNone)
	})
}

func (l *Loop) followUpOne(
	ctx context.Context, snap derive.Snapshot, t *tick, ticket reconcile.Ticket,
	picked reconcile.FollowUpPayload, cause derive.FollowUpCause,
) (handled, error) {
	promptText := picked.Message
	url := derive.TicketURL(ticket.URL)
	if t.obs.Runs[url].Alive {
		return handled{}, errIntentPending
	}
	worktreePath, refusal := idleWorktreeFor(ticket.Plan(), t.obs)
	if refusal != "" {
		return l.refuse(ctx, ticket.URL, reconcile.EventFollowUpRefused, refusal)
	}
	if !snap.SlotFree(false, t.started()) {
		return handled{}, errIntentPending
	}

	baselineSHA, err := l.baseline(ctx, ticket)
	if err != nil {
		return handled{}, err
	}
	spec := spawnSpec{
		ticket: ticket, worktree: worktreePath, baseline: baselineSHA,
		kind: derive.RunKindFollowUp, message: promptText, cause: cause, review: picked.Comments,
	}
	followUp := reconcile.FollowUpPrompt{
		Message: promptText, Comments: len(picked.Comments),
		Attachment: l.reviewAttachmentPath(reconcile.RunIDPlaceholder),
	}

	launched, _ := snap.Entry(url)
	spec.choice = launched.Ticket.Choice
	if picked.Model != "" {
		spec.choice.Model = picked.Model
	}
	if picked.Effort != "" {
		spec.choice.Effort = option.Some(picked.Effort)
	}
	session, _ := snap.Session(url)
	sessionID, err := l.resumableSession(session)
	if err != nil {
		return handled{}, fmt.Errorf("find resumable session: %w", err)
	}
	if sessionID != "" {
		outcome := derive.OutcomeFailed
		if launched.Run.IsSome() {
			outcome = launched.Run.Unwrap().Outcome.UnwrapOr(derive.OutcomeFailed)
		}
		followUp.Resume = option.Some(outcome)
		spec.resumeSessionID = sessionID
	}
	spec.prompt = followUp.Compose()
	if launched.State.FailingChecks() {
		logs, err := l.failedLogs(ctx, ticket, launched, t.obs)
		if err != nil {
			return handled{}, err
		}
		spec.prompt += logs
	}
	runID, err := l.spawnRun(ctx, t, spec)
	if err != nil {
		return handled{}, fmt.Errorf("spawn follow-up: %w", err)
	}
	if slices.Contains(t.spawned, url) {
		t.obs.MarkAlive(url)
	}
	return spawned(runID), nil
}

func (l *Loop) failedLogs(
	ctx context.Context, ticket reconcile.Ticket, entry derive.Entry, obs derive.Observation,
) (string, error) {
	var b strings.Builder
	for _, c := range entry.RedChecks(obs.PRs[ticket.Ref()].Checks) {
		b.WriteString("\n\n")
		log, err := l.forge.FailedLog(ctx, l.checkout(ticket.Repo), c.DetailsURL)
		if err != nil {
			b.WriteString(reconcile.ComposeCILogUnavailable(c.Name))
			if eventErr := l.event(ctx, ticket.URL, reconcile.EventCILogUnavailable, c.Name+": "+err.Error()); eventErr != nil {
				return "", eventErr
			}
			continue
		}
		b.WriteString(reconcile.ComposeCILog(c.Name, log))
	}
	return b.String(), nil
}

func (l *Loop) resumableSession(sessionID string) (string, error) {
	if sessionID == "" {
		return "", nil
	}
	projects, err := os.ReadDir(l.cfg.ClaudeProjectsDir)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read claude projects dir: %w", err)
	}
	for _, project := range projects {
		transcript := filepath.Join(l.cfg.ClaudeProjectsDir, project.Name(), sessionID+".jsonl")
		if _, err := os.Stat(transcript); err == nil {
			return sessionID, nil
		}
	}
	return "", nil
}

func (l *Loop) applyCancelIntents(ctx context.Context, in derive.Input) error {
	return l.eachPendingIntent(ctx, in, derive.VerbCancel, func(intent derive.Intent) (handled, error) {
		ticketID := string(intent.Ticket)
		switch err := l.reconcile.Absorb(ctx, reconcile.Absorption{Disarm: []derive.TicketURL{intent.Ticket}}); {
		case errors.Is(err, reconcile.ErrArmedDependent):
			return l.refuse(ctx, ticketID, reconcile.EventLaunchCancelled, "disarm refused: "+err.Error())
		case err != nil:
			return handled{}, fmt.Errorf("disarm ticket: %w", err)
		}
		return succeeded, l.event(ctx, ticketID, reconcile.EventLaunchCancelled, "ticket disarmed")
	})
}

func (l *Loop) applyReRunIntents(
	ctx context.Context, snap derive.Snapshot, t *tick, byURL map[derive.TicketURL]reconcile.Ticket,
) error {
	return l.eachIntentEntry(ctx, snap, derive.VerbReRun, func(_ derive.Intent, entry derive.Entry) (handled, error) {
		ticket, ok := byURL[entry.Ticket.URL]
		if !ok {
			return failedWith(untrackedTicket), nil
		}
		baseBranch := entry.Unlock.BaseBranch
		if baseBranch == "" {
			baseBranch = derive.DefaultBaseBranch
		}
		switch {
		case !entry.Unlock.Unlocked:
			return failedWith(string(entry.Unlock.Reason)), nil
		case entry.RedBlocker != "":
			return failedWith(fmt.Sprintf("waiting on %s's CI", entry.RedBlocker)), nil
		}
		return l.reRunOne(ctx, snap, t, ticket, entry, baseBranch)
	})
}

func (l *Loop) reRunOne(
	ctx context.Context, snap derive.Snapshot, t *tick, ticket reconcile.Ticket, entry derive.Entry, baseBranch string,
) (handled, error) {
	launched, promptHash := entry.Ticket, entry.PromptHash
	begin := l.startOf(entry, t.obs)
	if !snap.SlotFree(begin.step.Command, t.started()) {
		return handled{}, errIntentPending
	}
	worktreePath, ok := t.obs.Worktrees[ticket.Ref()]
	if !ok {
		if err := git.DeleteBranchIfExists(ctx, l.checkout(ticket.Repo), ticket.Branch); err != nil {
			return handled{}, fmt.Errorf("clear stale branch before re-cutting %s: %w", ticket.Branch, err)
		}
		runID, err := l.cutAndSpawn(ctx, t, ticket, launched, baseBranch, entry.Unlock.BlockersMerged, promptHash, begin)
		if err != nil {
			return handled{}, fmt.Errorf("re-cut %s: %w", ticket.Branch, err)
		}
		return spawned(runID), nil
	}

	if conflict, err := l.refreshForReRun(ctx, t, entry, worktreePath, baseBranch); err != nil || conflict != "" {
		if err != nil {
			return l.refuse(ctx, ticket.URL, reconcile.EventRefreshRefused, err.Error())
		}
		return failedWith(conflict), nil
	}

	baselineSHA, err := l.baseline(ctx, ticket)
	if err != nil {
		return handled{}, err
	}
	runID, err := l.spawnRun(ctx, t, begin.spec(ticket, launched, worktreePath, baselineSHA, promptHash, nil))
	if err != nil {
		return handled{}, fmt.Errorf("spawn re-run in %s: %w", worktreePath, err)
	}
	return spawned(runID), nil
}

func (l *Loop) applyRemoveWorktreeIntents(ctx context.Context, snap derive.Snapshot, obs derive.Observation) error {
	seen := map[derive.TicketURL]bool{}
	return l.eachIntentEntry(ctx, snap, derive.VerbRemoveWorktree,
		func(intent derive.Intent, e derive.Entry) (handled, error) {
			if seen[intent.Ticket] {
				return succeeded, nil
			}
			seen[intent.Ticket] = true
			return l.removeWorktreeOne(ctx, e, snap.Removal(e.Ticket.URL), obs)
		})
}

func (l *Loop) queueAutoRemovals(ctx context.Context, snap derive.Snapshot) error {
	for _, url := range snap.AutoRemovals() {
		request := reconcile.VerbRequest{
			Ticket: string(url), Verb: derive.VerbRemoveWorktree, At: l.clock.Now(), QueuedBy: derive.QueuedByLoop,
		}
		if _, err := l.reconcile.Queue(ctx, request); err != nil {
			return fmt.Errorf("queue removal of %s: %w", url, err)
		}
	}
	return nil
}

const (
	proofAbsent = "absent"
	proofMerged = "merged"
	proofForced = "forced"
)

func (l *Loop) removeWorktreeOne(
	ctx context.Context, e derive.Entry, removal derive.Removal, obs derive.Observation,
) (handled, error) {
	ticket := e.Ticket
	url := string(ticket.URL)
	refuse := func(reason string, unpushed ...kernel.SHA) (handled, error) {
		detail, err := reconcile.RemoveWorktreeRefusedPayload{Reason: reason, Unpushed: unpushed}.Encode()
		if err != nil {
			return handled{}, err
		}
		return failedWith(reason), l.event(ctx, url, reconcile.EventRemoveWorktreeRefused, detail)
	}

	if removal.Refusal != "" {
		return refuse(removal.Refusal)
	}

	report, err := l.insights.Ticket(ctx, url, spend.Result{})
	if err != nil {
		return handled{}, fmt.Errorf("report %s: %w", url, err)
	}
	settlement := reconcile.Settlement{
		Outcome: reconcile.SettledClosed, LaunchToMerge: report.LaunchToMerge, PushesToGreen: report.PushesToGreen,
		Runs: len(report.Runs), CostUSD: report.CostUSD,
	}
	pr := obs.PRs[ticket.Ref()]
	if pr.Number > 0 {
		settlement.PRNumber = option.Some(pr.Number)
	}
	if pr.State == derive.Merged {
		settlement.Outcome = reconcile.SettledMerged
	}
	repoPath := l.checkout(ticket.Repo)

	removed := reconcile.WorktreeRemovedPayload{Proof: proofAbsent}
	if _, present := obs.Worktrees[ticket.Ref()]; present {
		var refusal string
		var unpushed []kernel.SHA
		var err error
		if removed, refusal, unpushed, err = l.removeWorktree(ctx, ticket, removal); err != nil {
			return handled{}, err
		}
		if refusal != "" {
			return refuse(refusal, unpushed...)
		}
	}

	if !obs.ClosedIssues[ticket.URL] {
		if err := l.forge.CloseIssue(ctx, repoPath, url); err != nil {
			return refuse(err.Error())
		}
	}

	detail, err := removed.Encode()
	if err != nil {
		return handled{}, err
	}
	if err := l.event(ctx, url, reconcile.EventWorktreeRemoved, detail); err != nil {
		return handled{}, fmt.Errorf("record worktree removed: %w", err)
	}
	if err := l.reconcile.Withdraw(ctx, derive.TicketURL(url), l.clock.Now(), settlement); err != nil {
		return handled{}, fmt.Errorf("withdraw %s: %w", url, err)
	}
	return succeeded, nil
}

func (l *Loop) removeWorktree(
	ctx context.Context, ticket derive.Ticket, removal derive.Removal,
) (removed reconcile.WorktreeRemovedPayload, refusal string, unpushed []kernel.SHA, err error) {
	url := string(ticket.URL)
	repoPath := l.checkout(ticket.Repo)
	provenTips := make([]string, len(removal.ProvenTips))
	for i, tip := range removal.ProvenTips {
		provenTips[i] = string(tip)
	}
	state, err := git.RemovalStateFor(ctx, repoPath, ticket.Branch, provenTips...)
	if err != nil {
		return removed, "", nil, fmt.Errorf("check unpushed commits for %s: %w", url, err)
	}
	switch state {
	case git.RemovableByMerged:
		removed.Proof = proofMerged
	case git.RemovableByForce:
		removed.Proof = proofForced
	case git.NotRemovable:
		unpushed, err = unpushedCommits(ctx, repoPath, ticket.Branch)
		return removed, "worktree holds unpushed commits", unpushed, err
	case git.RemovalUnknown:
		return removed, "", nil, fmt.Errorf("check unpushed commits for %s: removal state is unknown", url)
	}
	tip, err := git.RevParse(ctx, repoPath, "refs/heads/"+ticket.Branch)
	if err != nil {
		return removed, "", nil, fmt.Errorf("read tip of %s: %w", url, err)
	}
	removed.Tip = kernel.SHA(tip)

	err = l.worktrees.Remove(ctx, repoPath, ticket.Branch)
	switch {
	case errors.Is(err, treepad.ErrPostHook):
		l.logger.Warn("post hook failed after removing worktree", "ticket", url, "err", err)
	case errors.Is(err, treepad.ErrDirty):
		return removed, "worktree is dirty", nil, nil
	case err != nil:
		unpushed, unpushedErr := unpushedCommits(ctx, repoPath, ticket.Branch)
		return removed, err.Error(), unpushed, unpushedErr
	}
	return removed, "", nil, nil
}

func unpushedCommits(ctx context.Context, repoPath, branch string) ([]kernel.SHA, error) {
	commits, err := git.UnpushedCommits(ctx, repoPath, branch)
	if err != nil {
		return nil, fmt.Errorf("name unpushed commits on %s: %w", branch, err)
	}
	unpushed := make([]kernel.SHA, len(commits))
	for i, c := range commits {
		unpushed[i] = kernel.SHA(c)
	}
	return unpushed, nil
}

func (l *Loop) pruneRunLogs(ids []derive.RunID) {
	for _, id := range ids {
		for _, ext := range []string{"jsonl", "prompt", "handoff.md", "system.md", derive.ReviewAttachmentName} {
			path := filepath.Join(l.ws.RunsDir, fmt.Sprintf("%d.%s", id, ext))
			if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				l.logger.Warn("remove run file", "path", path, "err", err)
			}
		}
	}
}
