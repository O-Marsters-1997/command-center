package view

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

const InboxWait = 25 * time.Second

type Inbox struct {
	Seq         uint64      `json:"seq"`
	Counts      InboxCounts `json:"counts"`
	WeekUsedPct float64     `json:"week_used_pct"`
	Rows        []InboxRow  `json:"rows"`
}

type InboxCounts struct {
	NeedYou  int `json:"need_you"`
	Escalate int `json:"escalate"` // asked + stuck
	Running  int `json:"running"`
	WithYou  int `json:"with_you"`
}

type InboxRow struct {
	Ticket    string           `json:"ticket"` // owner/repo#n
	Title     string           `json:"title"`
	URL       string           `json:"url"`
	PRURL     string           `json:"pr_url"`
	Worktree  string           `json:"worktree"`
	Machine   string           `json:"machine"`
	State     derive.State     `json:"state" jsonschema:"type=string"`
	Attention derive.Attention `json:"attention"`
	Reason    string           `json:"reason"`
	Session   string           `json:"session"` // "" when not resumable (ADR 18)
	SpendPct  float64          `json:"spend_pct"`
	CtxPct    *int             `json:"ctx_pct" jsonschema:"nullable"`
	Question  *derive.Question `json:"question" jsonschema:"nullable"`
	Verbs     []InboxVerb      `json:"verbs"`
	Primary   derive.Verb      `json:"primary" jsonschema:"nullable"`
}

var ReservedKeys = []string{"j", "k", "o", "escape", "0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}

type InboxVerb struct {
	Verb      derive.Verb `json:"verb"`
	Label     string      `json:"label"`
	Key       string      `json:"key"`
	NeedsNote bool        `json:"needs_note"`
}

func inboxVerbs(snap derive.Snapshot, entry derive.Entry) ([]InboxVerb, derive.Verb) {
	verbs := []InboxVerb{}
	primary := derive.Primary(entry.State)
	offeredPrimary := false
	for _, v := range snap.OfferedVerbs(entry) {
		if !v.IsRowVerb() {
			continue
		}
		spec := verbTable[v]
		verbs = append(verbs, InboxVerb{
			Verb: v, Label: cmp.Or(spec.label, string(v)), Key: spec.key, NeedsNote: v == derive.VerbFollowUp,
		})
		offeredPrimary = offeredPrimary || v == primary
	}
	if !offeredPrimary {
		primary = derive.VerbUnknown
	}
	return verbs, primary
}

var attentionOrder = []derive.Attention{
	derive.AttentionAsked, derive.AttentionStuck, derive.AttentionReview,
	derive.AttentionWithYou, derive.AttentionHousekeeping,
}

func (r *Reader) Inbox(ctx context.Context, now time.Time, after uint64) (Inbox, error) {
	seq, err := r.awaitFrame(ctx, after)
	if err != nil {
		return Inbox{}, err
	}
	f, err := r.loadFrame(ctx, now, Params{})
	if err != nil {
		return Inbox{}, fmt.Errorf("load frame: %w", err)
	}
	rows, err := r.spentRows(ctx, f)
	if err != nil {
		return Inbox{}, err
	}
	machine, _ := os.Hostname()
	inbox := Inbox{Seq: seq, Rows: []InboxRow{}}
	inbox.Counts.Running = f.chrome.Running
	if reading, ok := f.spent.Readings[spend.SevenDay]; ok {
		inbox.WeekUsedPct = reading.Utilization * 100
	}
	for _, row := range rows {
		entry, ok := f.snap.Entry(derive.TicketURL(row.URL))
		if !ok || entry.Attention == derive.AttentionNone {
			continue
		}
		inbox.Rows = append(inbox.Rows, inboxRow(r.logs, f, row, entry, machine))
	}
	slices.SortStableFunc(inbox.Rows, func(a, b InboxRow) int {
		return cmp.Compare(slices.Index(attentionOrder, a.Attention), slices.Index(attentionOrder, b.Attention))
	})
	for _, row := range inbox.Rows {
		switch row.Attention {
		case derive.AttentionAsked, derive.AttentionStuck:
			inbox.Counts.Escalate++
			inbox.Counts.NeedYou++
		case derive.AttentionReview:
			inbox.Counts.NeedYou++
		case derive.AttentionWithYou:
			inbox.Counts.WithYou++
		case derive.AttentionNone, derive.AttentionHousekeeping:
		}
	}
	return inbox, nil
}

func (r *Reader) awaitFrame(ctx context.Context, after uint64) (uint64, error) {
	wait := InboxWait
	if after == 0 {
		wait = 0
	}
	waitCtx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	latest := r.board.Wait(waitCtx, after)
	if latest == nil {
		return 0, ErrStarting
	}
	return latest.Seq, nil
}

func inboxRow(logs harness.Logs, f frame, row Row, entry derive.Entry, machine string) InboxRow {
	session, _ := f.snap.Session(entry.Ticket.URL)
	var question *derive.Question
	if run, ok := entry.Run.Get(); ok && entry.Attention == derive.AttentionAsked {
		q := derive.ParseQuestion(run.Question)
		question = &q
	}
	verbs, primary := inboxVerbs(f.snap, entry)
	return InboxRow{
		Verbs: verbs, Primary: primary,
		Ticket: row.Repo + row.Ref, Title: row.Title, URL: row.URL, PRURL: row.PRURL,
		Worktree: row.Worktree, Machine: machine, State: row.State, Attention: entry.Attention,
		Reason: row.Reason, Session: session, SpendPct: row.SpendPctWeek, CtxPct: contextPct(logs, row.LogPath),
		Question: question,
	}
}

func contextPct(logs harness.Logs, logPath string) *int {
	if logPath == "" {
		return nil
	}
	metrics, err := logs.Metrics(logPath)
	if err != nil {
		return nil
	}
	use, ok := logs.LastContext(metrics.Requests).Get()
	if !ok {
		return nil
	}
	pct := int(use.Used * 100 / use.Window)
	return &pct
}
