package view

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

const noReading = "—"

func (r *Reader) fillDetail(
	ctx context.Context, now time.Time, page *RepoPage, repo repos.Repo, offers map[string][]ImportOffer,
) error {
	f, err := r.loadFrame(ctx, now, Params{})
	if err != nil {
		return fmt.Errorf("load frame: %w", err)
	}
	state := bannerState(repo)
	page.Glyph, _ = bannerWords(state, repo)
	page.Checks = page.Banner.Steps
	page.Status = repoStatus(state, page.Checks)

	rows := rowsIn(page.Tickets.Groups)
	page.Worktrees = r.worktreeRows(f.in.Obs.Worktrees, rows, repo.Name)
	page.KPIs = r.detailKPIs(now, repo, page.Worktrees)

	settings := f.in.Obs.Settings[repo.Name]
	page.Protected = slices.Clone(settings.Protect)
	page.Settings = settingRows(settings, cmp.Or(repo.SettingsSource, "defaults"))

	if repo.Phase == derive.RepoReady {
		intents, err := r.reconcile.PendingIntents(ctx, derive.VerbImport)
		if err != nil {
			return fmt.Errorf("load pending imports: %w", err)
		}
		page.Offers = featureOffers(f, repo, offers, intents)
	}
	page.RemoveRisk = Confirm{
		Title: "Remove " + repo.Name + "?",
		Body:  repo.Name + " stops being tracked. Its worktrees and tickets stay where they are.",
		Risk: []viewkit.Figure{
			{Label: "Worktrees", Value: fmt.Sprint(len(page.Worktrees))},
			{Label: "Open tickets", Value: fmt.Sprint(openByRepo(rows)[repo.Name])},
		},
		Action: "remove",
	}
	return nil
}

func (r *Reader) worktreeRows(paths map[derive.BranchRef]string, rows []Row, repo string) []WorktreeRow {
	out := []WorktreeRow{}
	for ref, path := range paths {
		if ref.Repo != repo {
			continue
		}
		wt := WorktreeRow{Path: path, Ref: ref.Branch, Glyph: derive.GlyphUnknown, Size: noReading}
		if i := slices.IndexFunc(rows, func(row Row) bool { return row.Branch == ref.Branch }); i >= 0 {
			wt.Glyph, wt.Age, wt.Session = rows[i].Glyph, rows[i].Updated.Age, rows[i].Ref
		}
		if reading, ok := r.disk.Get(path); ok {
			wt.Size = formatBytes(reading.Bytes)
		}
		out = append(out, wt)
	}
	slices.SortFunc(out, func(a, b WorktreeRow) int { return strings.Compare(a.Path, b.Path) })
	return out
}

func (r *Reader) detailKPIs(now time.Time, repo repos.Repo, worktrees []WorktreeRow) []viewkit.Figure {
	var total int64
	measured := false
	for _, wt := range worktrees {
		if reading, ok := r.disk.Get(wt.Path); ok {
			total += reading.Bytes
			measured = true
		}
	}
	disk, sync := noReading, "never"
	if measured {
		disk = formatBytes(total)
	}
	if !repo.SettingsReadAt.IsZero() {
		sync = relative(now, repo.SettingsReadAt).Age
	}
	return []viewkit.Figure{
		{Label: "Worktrees", Value: fmt.Sprint(len(worktrees))},
		{Label: "Disk", Value: disk},
		{Label: "Last sync", Value: sync},
	}
}

func settingRows(s derive.RepoSettings, source string) []Setting {
	stacking := "off"
	if s.Stacking {
		stacking = "on"
	}
	rows := []Setting{
		{Label: "Settings from", Value: source, Mono: true},
		{Label: "Tracker", Value: cmp.Or(s.Tracker, "github")},
		{Label: "Stacking", Value: stacking},
		{Label: "Raise", Value: string(cmp.Or(s.Raise, derive.RaiseAuto))},
	}
	if s.CompatCheck != "" {
		rows = append(rows, Setting{Label: "Compat check", Value: s.CompatCheck, Mono: true})
	}
	if len(s.VerifyCommand) > 0 {
		rows = append(rows, Setting{Label: "Verify command", Value: strings.Join(s.VerifyCommand, " "), Mono: true})
	}
	return rows
}

func formatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGT"[exp])
}
