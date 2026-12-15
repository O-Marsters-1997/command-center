package loop

import (
	"context"
	"errors"
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func (l *Loop) applyRefreshIntents(ctx context.Context, snap derive.Snapshot, obs derive.Observation) error {
	ctx = withSnapshot(ctx, snap)
	ticketIntents, orphanIntents := partitionRefreshIntents(snap)
	for _, r := range snap.Refreshes() {
		e, _ := snap.Entry(r.Ticket)
		result, err := l.refreshOne(ctx, snap, obs, e.Ticket, r.Row, r.Requested)
		if err != nil {
			return fmt.Errorf("%s/%s: %w", e.Ticket.Repo, e.Ticket.Branch, err)
		}
		if r.Requested {
			if err := l.consumeAll(ctx, ticketIntents[r.Ticket], result); err != nil {
				return err
			}
		}
	}
	return l.consumeAll(ctx, orphanIntents, failedWith(untrackedTicket))
}

func (l *Loop) consumeAll(ctx context.Context, intents []derive.Intent, result handled) error {
	return l.consumeEach(ctx, intents, func(derive.Intent) (handled, error) { return result, nil })
}

func partitionRefreshIntents(snap derive.Snapshot) (byTicket map[derive.TicketURL][]derive.Intent,
	orphans []derive.Intent) {
	byTicket = map[derive.TicketURL][]derive.Intent{}
	for _, i := range snap.Intents(derive.VerbRefresh) {
		if _, ok := snap.Entry(i.Ticket); ok {
			byTicket[i.Ticket] = append(byTicket[i.Ticket], i)
		} else {
			orphans = append(orphans, i)
		}
	}
	return byTicket, orphans
}

func conflictDetail(branchTip, baseTip derive.SHA, mergeErr error) string {
	return fmt.Sprintf("%s %s %s", branchTip, baseTip, mergeErr)
}

func (l *Loop) refreshOne(
	ctx context.Context, snap derive.Snapshot, obs derive.Observation, ticket derive.Ticket, row derive.PushRow,
	requested bool,
) (handled, error) {
	url := string(ticket.URL)
	branch := ticket.Branch
	refuse := func(detail string) (handled, error) {
		if !requested || snap.Conflict(ticket.URL).IsSome() {
			return failedWith(detail), nil
		}
		return l.refuse(ctx, url, reconcile.EventRefreshRefused, detail)
	}

	entry, _ := snap.Entry(ticket.URL)
	if entry.HoldsWorktree() {
		return refuse(derive.HeldWorktreeRefusal)
	}
	worktreePath, refusal := idleWorktreeFor(ticket, obs)
	if refusal != "" {
		return refuse(refusal)
	}
	if obs.MidMerge[ticket.Ref()] {
		return failedWith("a merge is already in progress"), nil
	}

	if err := git.MergeFFOnly(ctx, worktreePath, "origin/"+branch); err != nil {
		return l.refuse(ctx, url, reconcile.EventRefreshRefused, err.Error())
	}

	unlock := entry.Unlock
	if !unlock.Unlocked {
		return refuse(string(unlock.Reason))
	}
	restacked, detail, err := advanceOnto(ctx, worktreePath, ticket.Repo, unlock.BaseBranch, row, obs)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return handled{}, fmt.Errorf("advance %s: %w", url, ctxErr)
		}
		conflicted, midErr := git.MidMerge(ctx, worktreePath)
		if midErr != nil {
			return handled{}, fmt.Errorf("check %s for a conflict: %w", worktreePath, errors.Join(err, midErr))
		}
		if !conflicted {
			return handled{}, fmt.Errorf("advance %s: %w", url, err)
		}
		if restacked {
			if err := l.event(ctx, url, reconcile.EventRestacked, detail+", conflicted"); err != nil {
				return handled{}, fmt.Errorf("record restack of %s: %w", url, err)
			}
		}
		baseTip := obs.BranchTips[derive.BranchRef{Repo: ticket.Repo, Branch: unlock.BaseBranch}]
		conflicts, pathsErr := conflictPaths(ctx, worktreePath)
		if pathsErr != nil {
			launched, _ := snap.Entry(ticket.URL)
			l.ticketLogger(url, 0, launched.LaunchID).WarnContext(ctx, "read conflicted paths", "err", pathsErr)
		}
		conflict := reconcile.RefreshConflict{
			Ticket: derive.TicketURL(url), Detail: conflictDetail(obs.BranchTips[ticket.Ref()], baseTip, err),
			Paths: conflicts,
		}
		if err := l.reconcile.RecordRefreshConflict(ctx, conflict); err != nil {
			return handled{}, fmt.Errorf("record conflict of %s: %w", url, err)
		}
		return failedWith("merge conflict with origin/" + unlock.BaseBranch), nil
	}

	kind := reconcile.EventRefreshed
	if restacked {
		kind = reconcile.EventRestacked
	}
	if err := l.event(ctx, url, kind, fmt.Sprintf("merged origin/%s then %s", branch, detail)); err != nil {
		return handled{}, fmt.Errorf("record %s of %s: %w", kind, url, err)
	}
	return succeeded, nil
}

func (l *Loop) refreshForReRun(
	ctx context.Context, t *tick, entry derive.Entry, worktreePath, base string,
) (conflict string, err error) {
	ticket := entry.Ticket
	ref := "origin/" + base
	if t.obs.MidMerge[ticket.Ref()] {
		return "", errors.New("a merge is already in progress")
	}
	current, err := git.Ancestor(ctx, worktreePath, ref, "HEAD")
	if err != nil {
		return "", fmt.Errorf("check %s is on %s: %w", ref, ticket.Branch, err)
	}
	if current {
		return "", nil
	}
	ahead, err := git.CommitsSince(ctx, worktreePath, ref, "HEAD")
	if err != nil {
		return "", fmt.Errorf("count commits on %s: %w", ticket.Branch, err)
	}
	var advance error
	switch {
	case ahead == 0:
		return "", wrapGit("fast-forward to "+ref, git.MergeFFOnly(ctx, worktreePath, ref))
	case entry.LastPush.IsSome() || t.obs.PRs[ticket.Ref()].State == derive.Open:
		advance = git.Merge(ctx, worktreePath, ref)
	default:
		mergeBase, err := git.MergeBase(ctx, worktreePath, ref, "HEAD")
		if err != nil {
			return "", fmt.Errorf("rebase %s: %w", ticket.Branch, err)
		}
		advance = git.Rebase(ctx, worktreePath, ref, mergeBase)
	}
	if advance == nil {
		return "", nil
	}
	conflicted, err := git.MidMerge(ctx, worktreePath)
	if err != nil {
		return "", fmt.Errorf("check %s for a conflict: %w", worktreePath, errors.Join(advance, err))
	}
	if !conflicted {
		return "", fmt.Errorf("refresh %s: %w", ticket.Branch, advance)
	}
	url := string(ticket.URL)
	conflicts, pathsErr := conflictPaths(ctx, worktreePath)
	if pathsErr != nil {
		l.ticketLogger(url, 0, entry.LaunchID).WarnContext(ctx, "read conflicted paths", "err", pathsErr)
	}
	baseTip := t.obs.BranchTips[derive.BranchRef{Repo: ticket.Repo, Branch: base}]
	record := reconcile.RefreshConflict{
		Ticket: derive.TicketURL(url), Detail: conflictDetail(t.obs.BranchTips[ticket.Ref()], baseTip, advance),
		Paths: conflicts,
	}
	if err := l.reconcile.RecordRefreshConflict(ctx, record); err != nil {
		return "", fmt.Errorf("record conflict of %s: %w", url, err)
	}
	if err := git.MergeAbort(ctx, worktreePath); err != nil {
		return "", fmt.Errorf("abort refresh of %s: %w", ticket.Branch, err)
	}
	return "merge conflict with " + ref, nil
}

func conflictPaths(ctx context.Context, worktreePath string) ([]reconcile.ConflictPath, error) {
	paths, err := git.ConflictedPaths(ctx, worktreePath)
	if err != nil {
		return nil, fmt.Errorf("list conflicts: %w", err)
	}
	generated, err := git.GeneratedPaths(ctx, worktreePath, paths)
	if err != nil {
		return nil, fmt.Errorf("tag generated conflicts: %w", err)
	}
	conflicts := make([]reconcile.ConflictPath, len(paths))
	for i, path := range paths {
		conflicts[i] = reconcile.ConflictPath{Path: path, Generated: generated[path]}
	}
	return conflicts, nil
}

func advanceOnto(
	ctx context.Context, worktreePath, repo, base string, row derive.PushRow, obs derive.Observation,
) (bool, string, error) {
	ref := "origin/" + base
	boundary := string(restackBoundary(repo, row, obs))
	if boundary == "" {
		return false, ref, wrapGit("merge "+ref, git.Merge(ctx, worktreePath, ref))
	}
	kept, err := git.Ancestor(ctx, worktreePath, boundary, ref)
	if err != nil {
		return false, "", fmt.Errorf("check %s is an ancestor of %s: %w", boundary, ref, err)
	}
	if kept {
		return false, ref, wrapGit("merge "+ref, git.Merge(ctx, worktreePath, ref))
	}
	return true, fmt.Sprintf("restacked onto %s, dropping everything up to %s", ref, boundary),
		wrapGit("rebase onto "+ref, git.Rebase(ctx, worktreePath, ref, boundary))
}

func wrapGit(step string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", step, err)
}

func restackBoundary(repo string, row derive.PushRow, obs derive.Observation) derive.SHA {
	if row.BaseBranch == "" {
		return ""
	}
	if pr := obs.PRs[derive.BranchRef{Repo: repo, Branch: row.BaseBranch}]; pr.State == derive.Merged && pr.HeadOid != "" {
		return pr.HeadOid
	}
	return row.BaseSHAAtPush
}
