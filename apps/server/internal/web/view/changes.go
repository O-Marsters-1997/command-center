package view

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

var ErrNoLocalTip = apperr.NotFound("ticket has no local tip")

type ChangedFile struct {
	git.FileDiff `tstype:",extends"`
	ID           string                             `json:"id"` // "f-<index>"
	Protected    option.Option[reconcile.PathMatch] `json:"protected"`
	Gaps         []GapRow                           `json:"gaps"` // hidden lines before each hunk; len(Gaps) == len(Hunks)
	DiffHash     string                             `json:"diff_hash"`
	Bar          [5]string                          `json:"bar"`
}

type Changes struct {
	Ticket  derive.TicketURL      `json:"ticket"`
	Base    string                `json:"base"`
	Tip     derive.SHA            `json:"tip"`
	State   derive.State          `json:"state"`
	PR      option.Option[string] `json:"pr"` // the PR's URL once one is open
	Files   []ChangedFile         `json:"files"`
	Added   int                   `json:"added"`
	Deleted int                   `json:"deleted"`

	Comments map[string][]PendingComment `json:"comments"` // by path

	CanFollowUp bool `json:"can_follow_up"`
	CanRaise    bool `json:"can_raise"`
}

type TreeDir struct {
	Name  string    `json:"name"` // compacted: "internal/loop"
	Path  string    `json:"path"`
	Dirs  []TreeDir `json:"dirs"`
	Files []int     `json:"files"` // indexes into Changes.Files
}

type ChangesPage struct {
	Changes     `tstype:",extends"`
	SessionPath string         `json:"session_path"`
	Branch      string         `json:"branch"`
	Tree        TreeDir        `json:"tree"`
	Reason      derive.Reason  `json:"reason"`
	Request     RequestChanges `json:"request"`
}

type changeSet struct {
	board Board
	row   Row
	in    derive.Input
	entry derive.Entry
	tip   derive.SHA
	base  string
	diffs []git.FileDiff
}

func (r *Reader) loadChanges(ctx context.Context, now time.Time, ref SessionRef) (changeSet, error) {
	board, row, err := r.sessionRow(ctx, now, ref)
	if err != nil {
		return changeSet{}, err
	}
	in := board.in
	entry, ok := board.snap.Entry(derive.TicketURL(row.URL))
	if !ok {
		return changeSet{}, ErrSessionNotFound
	}
	tip := in.Obs.LocalTips[entry.Ticket.Ref()]
	if tip == "" {
		return changeSet{}, ErrNoLocalTip
	}
	base := entry.Unlock.BaseBranch
	diffs, err := git.Diff(ctx, config.CheckoutPath(r.dataDir, row.Repo), "origin/"+base, string(tip))
	if err != nil {
		return changeSet{}, fmt.Errorf("diff %s against origin/%s: %w", entry.Ticket.Branch, base, err)
	}
	return changeSet{board: board, row: row, in: in, entry: entry, tip: tip, base: base, diffs: diffs}, nil
}

func (r *Reader) Changes(ctx context.Context, now time.Time, ref SessionRef) (ChangesPage, error) {
	cs, err := r.loadChanges(ctx, now, ref)
	if err != nil {
		return ChangesPage{}, err
	}
	row, in, entry, tip, base, diffs := cs.row, cs.in, cs.entry, cs.tip, cs.base, cs.diffs
	pending, err := r.review.Comments(ctx, row.URL)
	if err != nil {
		return ChangesPage{}, fmt.Errorf("load review comments: %w", err)
	}

	owner, err := r.reconcile.OwnerSettings(ctx)
	if err != nil {
		return ChangesPage{}, fmt.Errorf("load owner settings: %w", err)
	}

	paths := make([]string, len(diffs))
	for i, d := range diffs {
		paths[i] = d.Path
	}
	settings := in.Obs.Settings[row.Repo]
	matches := reconcile.ClassifyPaths(paths, reconcile.DeliveryPolicy{Deny: settings.Deny, Protect: settings.Protect})
	changes := Changes{
		Ticket: derive.TicketURL(row.URL), Base: base, Tip: tip, State: entry.State, PR: option.None[string](),
		Comments:    map[string][]PendingComment{},
		CanFollowUp: slices.Contains(derive.Verbs(entry.State), derive.VerbFollowUp),
		CanRaise:    slices.Contains(derive.Verbs(entry.State), derive.VerbRaise),
	}
	for _, c := range pending {
		changes.Comments[c.Path] = append(changes.Comments[c.Path], PendingComment{ID: c.ID, ReviewComment: c})
	}
	if row.PRURL != "" {
		changes.PR = option.Some(row.PRURL)
	}
	for i, d := range diffs {
		file := ChangedFile{
			FileDiff: d, ID: "f-" + strconv.Itoa(i), Protected: option.None[reconcile.PathMatch](), Gaps: gapRows(d.Hunks),
		}
		file.DiffHash, file.Bar = file.diffHash(), file.bar()
		if i := slices.IndexFunc(matches, func(m reconcile.PathMatch) bool { return m.Path == d.Path }); i >= 0 {
			file.Protected = option.Some(matches[i])
		}
		changes.Files = append(changes.Files, file)
		changes.Added += d.Added
		changes.Deleted += d.Deleted
	}

	self := ref.Path()
	return ChangesPage{
		Changes:     changes,
		SessionPath: self,
		Branch:      row.Branch,
		Tree:        buildTree(changes.Files),
		Reason:      entry.Reason,
		Request:     NewRequestChanges(self, tip, changes.CanFollowUp, entry.Reason, "", pending, owner.FollowUp()),
	}, nil
}

func lineSide(l git.DiffLine) (derive.Side, int) {
	if l.Kind == git.LineDeleted {
		return derive.SideOld, l.OldLine
	}
	return derive.SideNew, l.NewLine
}

var ErrNoSuchLine = apperr.Invalid("no such diff line")

type CommentAnchor struct {
	Ticket derive.TicketURL `json:"ticket"`
	Tip    derive.SHA       `json:"tip"`
	Hunk   string           `json:"hunk"`
}

type DiffLine struct {
	Path string      `json:"path"`
	Side derive.Side `json:"side"`
	Line int         `json:"line"`
}

func (r *Reader) CommentAnchor(
	ctx context.Context, now time.Time, ref SessionRef, target DiffLine,
) (CommentAnchor, error) {
	cs, err := r.loadChanges(ctx, now, ref)
	if err != nil {
		return CommentAnchor{}, err
	}
	anchor := CommentAnchor{Ticket: derive.TicketURL(cs.row.URL), Tip: cs.tip}
	for _, f := range cs.diffs {
		if f.Path != target.Path {
			continue
		}
		for _, h := range f.Hunks {
			var b strings.Builder
			b.WriteString(h.Header)
			for _, l := range h.Lines {
				b.WriteString("\n" + linePrefix(l.Kind) + l.Text)
				if s, n := lineSide(l); s == target.Side && n == target.Line {
					anchor.Hunk = b.String()
					return anchor, nil
				}
			}
		}
	}
	inDiff := slices.ContainsFunc(cs.diffs, func(f git.FileDiff) bool { return f.Path == target.Path })
	if !inDiff || target.Side != derive.SideNew {
		return CommentAnchor{}, ErrNoSuchLine
	}
	text, err := git.FileLines(
		ctx, config.CheckoutPath(r.dataDir, cs.row.Repo), string(cs.tip), target.Path, target.Line, target.Line)
	if err != nil {
		return CommentAnchor{}, fmt.Errorf("read %s line %d: %w", target.Path, target.Line, err)
	}
	if len(text) == 0 {
		return CommentAnchor{}, ErrNoSuchLine
	}
	anchor.Hunk = fmt.Sprintf("@@ +%d @@\n %s", target.Line, text[0])
	return anchor, nil
}

func linePrefix(k git.LineKind) string {
	switch k {
	case git.LineAdded:
		return "+"
	case git.LineDeleted:
		return "-"
	case git.LineContext:
		return " "
	}
	return " "
}

func (r *Reader) SessionTicket(ctx context.Context, now time.Time, ref SessionRef) (derive.TicketURL, error) {
	_, row, err := r.sessionRow(ctx, now, ref)
	if err != nil {
		return "", err
	}
	return derive.TicketURL(row.URL), nil
}

func (r *Reader) SessionSnapshot(
	ctx context.Context, now time.Time, ref SessionRef,
) (derive.TicketURL, derive.Snapshot, error) {
	board, row, err := r.sessionRow(ctx, now, ref)
	if err != nil {
		return "", derive.Snapshot{}, err
	}
	return derive.TicketURL(row.URL), board.snap, nil
}

type RaiseResult struct {
	PRURL   string        `json:"prurl"`
	Problem derive.Reason `json:"problem"`
}

func (r *Reader) RaiseResult(ctx context.Context, now time.Time, ref SessionRef) (RaiseResult, error) {
	board, row, err := r.sessionRow(ctx, now, ref)
	if err != nil {
		return RaiseResult{}, err
	}
	entry, ok := board.snap.Entry(derive.TicketURL(row.URL))
	if !ok {
		return RaiseResult{}, ErrSessionNotFound
	}
	if entry.State == derive.AwaitingPR {
		return RaiseResult{Problem: "the tip has moved since you loaded this page; reload to see the new diff"}, nil
	}
	if entry.State == derive.PushFailed || entry.State == derive.PushRefused {
		return RaiseResult{Problem: entry.Reason}, nil
	}
	if row.PRURL != "" {
		return RaiseResult{PRURL: row.PRURL}, nil
	}
	search := "https://github.com/" + row.Repo + "/pulls?q=head%3A" + url.QueryEscape(entry.Ticket.Branch)
	return RaiseResult{PRURL: search}, nil
}

func buildTree(files []ChangedFile) TreeDir {
	var root TreeDir
	for i, f := range files {
		dir := &root
		if d := path.Dir(f.Path); d != "." {
			for _, seg := range strings.Split(d, "/") {
				j := slices.IndexFunc(dir.Dirs, func(c TreeDir) bool { return c.Name == seg })
				if j < 0 {
					dir.Dirs = append(dir.Dirs, TreeDir{Name: seg, Path: path.Join(dir.Path, seg)})
					j = len(dir.Dirs) - 1
				}
				dir = &dir.Dirs[j]
			}
		}
		dir.Files = append(dir.Files, i)
	}
	root.compact()
	return root
}

func (d *TreeDir) compact() {
	for i := range d.Dirs {
		c := &d.Dirs[i]
		for len(c.Files) == 0 && len(c.Dirs) == 1 {
			only := c.Dirs[0]
			c.Name += "/" + only.Name
			c.Path, c.Dirs, c.Files = only.Path, only.Dirs, only.Files
		}
		c.compact()
	}
	slices.SortFunc(d.Dirs, func(a, b TreeDir) int { return cmp.Compare(a.Name, b.Name) })
}

func (f ChangedFile) diffHash() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\x00%s\x00%s\x00%t\x00", f.OldPath, f.Path, f.Kind, f.Binary)
	for _, hunk := range f.Hunks {
		b.WriteString(hunk.Header + "\x00")
		for _, l := range hunk.Lines {
			b.WriteString(linePrefix(l.Kind) + l.Text + "\x00")
		}
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:8])
}

type gapSpan struct {
	firstNew    int
	count       int
	oldMinusNew int
}

func gapSpans(hunks []git.Hunk) []gapSpan {
	spans := make([]gapSpan, len(hunks))
	next := 1
	for i, h := range hunks {
		first, oldFirst := h.NewStart, h.OldStart
		if h.NewLines == 0 {
			first++
		}
		if h.OldLines == 0 {
			oldFirst++
		}
		spans[i] = gapSpan{firstNew: next, count: max(0, first-next), oldMinusNew: oldFirst - first}
		next = first + h.NewLines
	}
	return spans
}

func hunkGaps(hunks []git.Hunk) []int {
	gaps := make([]int, len(hunks))
	for i, s := range gapSpans(hunks) {
		gaps[i] = s.count
	}
	return gaps
}

func gapRows(hunks []git.Hunk) []GapRow {
	counts := hunkGaps(hunks)
	rows := make([]GapRow, len(counts))
	for i, n := range counts {
		rows[i] = GapRow{Remaining: n, CanExpandAll: n < expandStep}
	}
	return rows
}

func (f ChangedFile) bar() [5]string {
	var cells [5]string
	total := f.Added + f.Deleted
	if total == 0 {
		return cells
	}
	added := (f.Added*5 + total/2) / total
	for i := range cells {
		cells[i] = "deleted"
		if i < added {
			cells[i] = "added"
		}
	}
	return cells
}
