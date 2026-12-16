package view

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type LaunchPreviewView struct {
	Summary string           `json:"summary"`
	Button  string           `json:"button"`
	Slots   LaunchMeter      `json:"slots"`
	Usage   LaunchMeter      `json:"usage"`
	Warn    string           `json:"warn"`
	Picks   []PreviewPickRow `json:"picks"`
	Then    []viewkit.Figure `json:"then"`
}

type LaunchMeter struct {
	Label string `json:"label"`
	Pct   int    `json:"pct"`
	Value string `json:"value"`
	Note  string `json:"note"`
	Warn  bool   `json:"warn"`
}

type PreviewPickRow struct {
	URL     string `json:"url"`
	Word    string `json:"word"`
	Refusal string `json:"refusal"`
}

func (r *Reader) LaunchPreview(ctx context.Context, now time.Time, picks []string) (LaunchPreviewView, error) {
	snap, err := r.Snapshot()
	if err != nil {
		return LaunchPreviewView{}, fmt.Errorf("load snapshot: %w", err)
	}
	spent, err := r.usage.Spend(ctx, now)
	if err != nil {
		return LaunchPreviewView{}, fmt.Errorf("load usage spend: %w", err)
	}
	return launchPreviewView(snap, derive.TicketURLs(picks), spent, now), nil
}

func launchPreviewView(
	snap derive.Snapshot,
	picks []derive.TicketURL,
	spent usage.Spend,
	now time.Time,
) LaunchPreviewView {
	p := snap.LaunchPreview(picks)
	var launch, arm, refuse int
	view := LaunchPreviewView{Picks: make([]PreviewPickRow, 0, len(p.Picks)), Then: make([]viewkit.Figure, 0, len(p.Then))}
	for _, pick := range p.Picks {
		row := PreviewPickRow{URL: string(pick.URL), Refusal: pick.Refusal}
		switch pick.Outcome {
		case derive.PreviewLaunch:
			launch++
			row.Word = "Launch now"
		case derive.PreviewArm:
			arm++
			row.Word = "Arm"
		case derive.PreviewRefuse:
			refuse++
			row.Word = "Refused"
		}
		view.Picks = append(view.Picks, row)
	}

	switch {
	case launch > 0 && arm > 0:
		view.Summary = fmt.Sprintf("Launches %d now, arms %d for later", launch, arm)
		view.Button = fmt.Sprintf("Launch %d now · arm %d", launch, arm)
	case launch > 0:
		view.Summary = fmt.Sprintf("Launches %d now", launch)
		view.Button = fmt.Sprintf("Launch %d now", launch)
	case arm > 0:
		view.Summary = fmt.Sprintf("Arms %d for later", arm)
		view.Button = fmt.Sprintf("Arm %d", arm)
	default:
		view.Summary, view.Button = "Nothing to launch", "Nothing to launch"
	}
	if refuse > 0 {
		view.Summary += fmt.Sprintf(" (%d refused)", refuse)
	}

	view.Slots = LaunchMeter{
		Label: "Slots",
		Value: fmt.Sprintf("%d of %d slots in use", p.SlotsUsed.Agents, p.Caps.Agents),
	}
	if p.Caps.Agents > 0 {
		view.Slots.Pct = min(100, p.SlotsUsed.Agents*100/p.Caps.Agents)
	}
	if arm > 0 {
		view.Slots.Note = "Armed tickets take a slot only when they launch."
	}
	five := limitOf(deriveGauge("five-hour", spend.FiveHour, spent, now), now)
	view.Usage = LaunchMeter{Label: five.Label, Pct: five.Pct, Value: five.Value, Note: five.Reset, Warn: five.Warn}
	if pause, ok := snap.Pause().Get(); ok {
		view.Warn = "Launching is paused, so nothing launches until it resumes"
		if pause.Cause == derive.PauseUsage {
			view.Warn = "Spend is paused, so nothing launches until it resumes"
		}
	}
	for _, step := range p.Then {
		launches := make([]string, len(step.Launches))
		for i, url := range step.Launches {
			launches[i] = ticketRef(string(url))
		}
		view.Then = append(view.Then, viewkit.Figure{
			Label: "When " + ticketRef(string(step.When)) + " merges",
			Value: strings.Join(launches, ", ") + " launches",
		})
	}
	return view
}

type WaveView struct {
	Name    string           `json:"name"`
	Glyph   derive.GlyphWord `json:"glyph"`
	Word    string           `json:"word"`
	Line    string           `json:"line"`
	Note    string           `json:"note"`
	Tickets []Row            `json:"tickets"`
}

func waveViews(waves []derive.Wave, rows []Row) []WaveView {
	byURL := make(map[string]Row, len(rows))
	for _, r := range rows {
		byURL[r.URL] = r
	}
	var views []WaveView
	for _, wave := range waves {
		view := WaveView{Name: fmt.Sprintf("Wave %d", wave.N), Tickets: []Row{}}
		merged := 0
		for _, url := range wave.Tickets {
			row, ok := byURL[string(url)]
			if !ok {
				continue
			}
			view.Tickets = append(view.Tickets, row)
			if row.State == derive.PRMerged {
				merged++
			}
		}
		view.Line = fmt.Sprintf("%d of %d merged", merged, len(view.Tickets))
		switch {
		case len(view.Tickets) > 0 && merged == len(view.Tickets):
			view.Glyph, view.Word = derive.GlyphDone, "merged"
		case len(wave.Waits) > 0:
			view.Glyph, view.Word = derive.GlyphBlocked, "blocked"
		default:
			view.Glyph, view.Word = derive.GlyphReady, "open"
		}
		view.Note = waitsNote(wave.Waits)
		views = append(views, view)
	}
	return views
}

func waitsNote(waits []derive.TicketURL) string {
	if len(waits) == 0 {
		return ""
	}
	return "Unlocks " + whenMerged(waits)
}

func whenMerged(waits []derive.TicketURL) string {
	refs := make([]string, len(waits))
	for i, url := range waits {
		refs[i] = ticketRef(string(url))
	}
	if len(refs) == 1 {
		return "when " + refs[0] + " merges"
	}
	last := len(refs) - 1
	return "when " + strings.Join(refs[:last], ", ") + " and " + refs[last] + " merge"
}
