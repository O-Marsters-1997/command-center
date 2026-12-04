package view

import (
	"fmt"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type WaveView struct {
	Name    string           `json:"name"`
	Glyph   derive.GlyphWord `json:"glyph"`
	Word    string           `json:"word"`
	Line    string           `json:"line"`
	Note    string           `json:"note"` // "Unlocks when #212 and #215 merge"
	Tickets []Row            `json:"tickets"`
}

func waveViews(feature string, snap derive.Snapshot, rows []Row) []WaveView {
	byURL := make(map[string]Row, len(rows))
	for _, r := range rows {
		byURL[r.URL] = r
	}
	var views []WaveView
	for _, wave := range derive.Waves(feature, snap) {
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
	refs := make([]string, len(waits))
	for i, url := range waits {
		refs[i] = ticketRef(string(url))
	}
	switch len(refs) {
	case 0:
		return ""
	case 1:
		return "Unlocks when " + refs[0] + " merges"
	}
	last := len(refs) - 1
	return "Unlocks when " + strings.Join(refs[:last], ", ") + " and " + refs[last] + " merge"
}
