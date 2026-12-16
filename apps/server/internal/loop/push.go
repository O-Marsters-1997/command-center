package loop

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func (l *Loop) pushPushable(ctx context.Context, snap derive.Snapshot, t *tick) error {
	for _, p := range snap.Pushable(t.obs) {
		e, _ := snap.Entry(p.Ticket)
		if _, err := l.pushOne(ctx, t, e, p); err != nil {
			return fmt.Errorf("%s/%s: %w", e.Ticket.Repo, e.Ticket.Branch, err)
		}
	}
	return nil
}

func (l *Loop) applyRetryPushIntents(ctx context.Context, snap derive.Snapshot, t *tick) error {
	return l.eachIntentEntry(ctx, snap, derive.VerbRetryPush, func(_ derive.Intent, e derive.Entry) (handled, error) {
		p, ok, err := l.pushAtGitTip(ctx, snap, t.obs, e)
		if err != nil {
			return handled{}, err
		}
		if !ok {
			return failedWith("there is nothing to push"), nil
		}
		return l.pushOne(ctx, t, e, p)
	})
}

func (l *Loop) applyRaiseIntents(ctx context.Context, snap derive.Snapshot, t *tick) error {
	return l.eachIntentEntry(ctx, snap, derive.VerbRaise, func(intent derive.Intent, e derive.Entry) (handled, error) {
		url := string(intent.Ticket)
		if e.State != derive.AwaitingPR {
			return l.refuse(ctx, url, reconcile.EventRaiseRefused, fmt.Sprintf("the ticket is %s, not awaiting PR", e.State))
		}
		p, ok, err := l.pushAtGitTip(ctx, snap, t.obs, e)
		if err != nil {
			return handled{}, err
		}
		if !ok || string(p.LocalTip) != intent.Payload {
			return l.refuse(ctx, url, reconcile.EventRaiseRefused, "the tip has moved since you reviewed it")
		}
		return l.pushOne(ctx, t, e, p)
	})
}

func (l *Loop) pushAtGitTip(
	ctx context.Context, snap derive.Snapshot, obs derive.Observation, e derive.Entry,
) (derive.Push, bool, error) {
	tip, err := git.BranchTip(ctx, l.checkout(e.Ticket.Repo), e.Ticket.Branch)
	if err != nil {
		l.ticketLogger(string(e.Ticket.URL), 0, e.LaunchID).
			Warn("read branch tip", "repo", e.Ticket.Repo, "branch", e.Ticket.Branch, "err", err)
		return derive.Push{}, false, nil
	}
	local := make(map[derive.BranchRef]derive.SHA, len(obs.LocalTips)+1)
	maps.Copy(local, obs.LocalTips)
	local[e.Ticket.Ref()] = derive.SHA(tip)
	obs.LocalTips = local
	p, ok := snap.Push(e.Ticket.URL, obs)
	return p, ok, nil
}

func (l *Loop) applyAdoptHeadIntents(ctx context.Context, snap derive.Snapshot, obs derive.Observation) error {
	return l.eachIntentEntry(ctx, snap, derive.VerbAdoptHead, func(intent derive.Intent, e derive.Entry) (handled, error) {
		pr := obs.PRs[e.Ticket.Ref()]
		if pr.State != derive.Open || pr.HeadOid == "" {
			return failedWith("the ticket has no open PR"), nil
		}
		if worktree := obs.Worktrees[e.Ticket.Ref()]; worktree != "" && obs.HeadDescends[e.Ticket.Ref()] {
			if err := git.MergeFFOnly(ctx, worktree, "origin/"+e.Ticket.Branch); err != nil {
				return handled{}, fmt.Errorf("bring %s up to its remote head: %w", e.Ticket.Branch, err)
			}
		}
		base := e.Unlock.BaseBranch
		baseSHA, err := git.RevParse(ctx, l.checkout(e.Ticket.Repo), "origin/"+base)
		if err != nil {
			return handled{}, fmt.Errorf("resolve origin/%s: %w", base, err)
		}
		push := reconcile.Push{
			Ticket: intent.Ticket, Tip: pr.HeadOid, BaseSHA: derive.SHA(baseSHA), BaseBranch: base, At: l.clock.Now(),
		}
		if e.LastPush.IsSome() {
			push.Protected = e.LastPush.Unwrap().Protected
		}
		if err := l.reconcile.RecordPush(ctx, push); err != nil {
			return handled{}, fmt.Errorf("record adopted head of %s: %w", e.Ticket.Branch, err)
		}
		adopted := fmt.Sprintf("adopted remote head %s", pr.HeadOid)
		return succeeded, l.event(ctx, string(intent.Ticket), reconcile.EventPushed, adopted)
	})
}

func sameProtectedPaths(now []reconcile.PathMatch, last option.Option[derive.PushRow]) bool {
	var before []reconcile.PathMatch
	if last.IsSome() {
		before = last.Unwrap().Protected
	}
	paths := func(ms []reconcile.PathMatch) []string {
		out := make([]string, len(ms))
		for i, m := range ms {
			out[i] = m.Path
		}
		slices.Sort(out)
		return out
	}
	return slices.Equal(paths(now), paths(before))
}

func pushBranch(ctx context.Context, repoPath, branch string, tip derive.SHA, restacked bool) error {
	recordedTip := string(tip)
	if !restacked || recordedTip == "" {
		return wrapGit("push "+branch, git.Push(ctx, repoPath, branch))
	}
	descended, err := git.Ancestor(ctx, repoPath, recordedTip, branch)
	if err != nil {
		return fmt.Errorf("check %s descends from %s: %w", branch, recordedTip, err)
	}
	if descended {
		return wrapGit("push "+branch, git.Push(ctx, repoPath, branch))
	}
	return wrapGit("force-push restacked "+branch, git.PushRestacked(ctx, repoPath, branch, recordedTip))
}

func classifyChanges(
	ctx context.Context, repoPath, base, branch string, settings derive.RepoSettings,
) ([]reconcile.PathMatch, map[string]git.FileStat, error) {
	stats, err := git.DiffStat(ctx, repoPath, "origin/"+base, branch)
	if err != nil {
		return nil, nil, fmt.Errorf("diff %s against origin/%s: %w", branch, base, err)
	}
	changed, err := git.CommittedPaths(ctx, repoPath, "origin/"+base, branch)
	if err != nil {
		return nil, nil, fmt.Errorf("list commits of %s against origin/%s: %w", branch, base, err)
	}
	counts := make(map[string]git.FileStat, len(stats))
	for _, s := range stats {
		changed = append(changed, s.Path)
		counts[s.Path] = s
	}
	slices.Sort(changed)
	changed = slices.Compact(changed)
	policy := reconcile.PathPolicy{Deny: settings.Deny, Protect: settings.Protect}
	matches := slices.DeleteFunc(reconcile.ClassifyPaths(changed, policy), func(m reconcile.PathMatch) bool {
		_, inNetDiff := counts[m.Path]
		return m.Tier == delivery.TierProtected && !inNetDiff
	})
	return matches, counts, nil
}

func (l *Loop) pushOne(ctx context.Context, tk *tick, e derive.Entry, p derive.Push) (handled, error) {
	obs := tk.obs
	t := e.Ticket
	url := string(t.URL)
	base := e.Unlock.BaseBranch
	repoPath := l.checkout(t.Repo)

	matches, counts, err := classifyChanges(ctx, repoPath, base, t.Branch, obs.Settings[t.Repo])
	if err != nil {
		return handled{}, err
	}
	if denied := reconcile.DeniedPaths(matches); len(denied) > 0 {
		detail, err := json.Marshal(denied)
		if err != nil {
			return handled{}, fmt.Errorf("encode denied paths: %w", err)
		}
		return l.refuse(ctx, url, reconcile.EventPushRefused, string(detail))
	}

	var lastPushed derive.SHA
	if e.LastPush.IsSome() {
		lastPushed = e.LastPush.Unwrap().PushedTip
	}
	if err := pushBranch(ctx, repoPath, t.Branch, lastPushed, p.Force); err != nil {
		return l.refuse(ctx, url, reconcile.EventPushFailed, err.Error())
	}

	protected := reconcile.ProtectedPaths(matches)
	for i, m := range protected {
		protected[i].Added, protected[i].Deleted = counts[m.Path].Added, counts[m.Path].Deleted
	}
	section := reconcile.ProtectedSection(protected)

	if obs.PRs[t.Ref()].State != derive.Open {
		pr, err := l.pullRequest(ctx, tk, t, repoPath, base)
		if err != nil {
			return l.refuse(ctx, url, reconcile.EventPushFailed, err.Error())
		}
		body := joinBody(p.Body, pr.Body)
		var labels []string
		if section != "" {
			body = strings.TrimSpace(body + "\n\n" + section)
			labels = []string{reconcile.ProtectedLabel}
		}
		worktree := obs.Worktrees[t.Ref()]
		req := gh.CreatePR{
			Base: base, Head: t.Branch, Title: pr.Title, Body: body, Draft: p.OpensAsDraft, Labels: labels,
		}
		if _, err := l.forge.CreatePR(ctx, worktree, req); err != nil {
			return l.refuse(ctx, url, reconcile.EventPushFailed, err.Error())
		}
	} else if section != "" && !sameProtectedPaths(protected, e.LastPush) {
		pr, err := l.pullRequest(ctx, tk, t, repoPath, base)
		if err != nil {
			return l.refuse(ctx, url, reconcile.EventPushFailed, err.Error())
		}
		body := strings.TrimSpace(joinBody(p.Body, pr.Body) + "\n\n" + section)
		number := obs.PRs[t.Ref()].Number
		if err := l.forge.EditPR(ctx, repoPath, number, body, []string{reconcile.ProtectedLabel}); err != nil {
			return l.refuse(ctx, url, reconcile.EventPushFailed, err.Error())
		}
	}

	baseSHA, err := git.RevParse(ctx, repoPath, "origin/"+base)
	if err != nil {
		return handled{}, fmt.Errorf("resolve origin/%s: %w", base, err)
	}
	push := reconcile.Push{
		Ticket: derive.TicketURL(url), Tip: p.LocalTip, BaseSHA: derive.SHA(baseSHA), BaseBranch: base, At: l.clock.Now(),
		Protected: protected,
	}
	if err := l.reconcile.RecordPush(ctx, push); err != nil {
		return handled{}, fmt.Errorf("record push of %s: %w", t.Branch, err)
	}
	detail := fmt.Sprintf("pushed %s to %s (base %s)", p.LocalTip, t.Branch, base)
	return succeeded, l.event(ctx, url, reconcile.EventPushed, detail)
}
