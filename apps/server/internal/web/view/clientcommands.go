package view

import (
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type ClientComment struct {
	ID      int64       `json:"id"`
	Ticket  string      `json:"ticket"`
	Tip     derive.SHA  `json:"tip"`
	Path    string      `json:"path"`
	Line    int         `json:"line"`
	Side    derive.Side `json:"side"`
	Body    string      `json:"body"`
	Deleted bool        `json:"deleted"`
}

type FeaturePreviewTicket struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

type FeaturePreview struct {
	Feature  string                 `json:"feature"`
	Workflow string                 `json:"workflow"`
	Revision int                    `json:"revision"`
	ReadyNow []FeaturePreviewTicket `json:"ready_now"`
	OnUnlock []FeaturePreviewTicket `json:"on_unlock"`
	Refusal  *string                `json:"refusal,omitempty"`
}

func (r *Reader) FeaturePreview(feature, workflow string) (FeaturePreview, error) {
	snap, err := r.Snapshot()
	if err != nil {
		return FeaturePreview{}, fmt.Errorf("load snapshot: %w", err)
	}
	out := FeaturePreview{
		Feature:  feature,
		Workflow: workflow,
		ReadyNow: []FeaturePreviewTicket{},
		OnUnlock: []FeaturePreviewTicket{},
	}
	titles := map[derive.TicketURL]string{}
	var picks []derive.TicketURL
	for _, e := range snap.Entries {
		if e.Ticket.Feature == feature {
			picks = append(picks, e.Ticket.URL)
			titles[e.Ticket.URL] = e.Ticket.Title
		}
	}
	if len(picks) == 0 {
		refusal := fmt.Sprintf("no tickets in feature %q", feature)
		out.Refusal = &refusal
		return out, nil
	}
	for _, pick := range snap.LaunchPreview(picks).Picks {
		t := FeaturePreviewTicket{URL: string(pick.URL), Title: titles[pick.URL]}
		switch pick.Outcome {
		case derive.PreviewLaunch:
			out.ReadyNow = append(out.ReadyNow, t)
		case derive.PreviewArm:
			out.OnUnlock = append(out.OnUnlock, t)
		case derive.PreviewRefuse:
			if out.Refusal == nil {
				refusal := pick.Refusal
				out.Refusal = &refusal
			}
		}
	}
	return out, nil
}
