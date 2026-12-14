package view

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

type RunEnd string

const (
	RunEndRunning      RunEnd = "running"
	RunEndWaitingOnYou RunEnd = "waiting_on_you"
	RunEndExitedOK     RunEnd = "exited_ok"
	RunEndExitedFailed RunEnd = "exited_failed"
)

type TurnWho string

const (
	TurnYou   TurnWho = "you"
	TurnAgent TurnWho = "agent"
	TurnTool  TurnWho = "tool"
	TurnFail  TurnWho = "fail"
)

type Transcript struct {
	Seq      uint64               `json:"seq"`
	SpendPct float64              `json:"spend_pct"`
	Ctx      *agentlog.ContextUse `json:"ctx"`
	Runs     []TranscriptRun      `json:"runs"`
}

type TranscriptRun struct {
	Index    int            `json:"index"`
	Kind     derive.RunKind `json:"kind"`
	Minutes  int            `json:"minutes"`
	SpendPct float64        `json:"spend_pct"`
	End      RunEnd         `json:"end"`
	Turns    []Turn         `json:"turns"`
}

type Turn struct {
	Who  TurnWho `json:"who"`
	Body string  `json:"body"`
}

func (r *Reader) ClientTranscript(ctx context.Context, now time.Time, ref string, after uint64) (Transcript, error) {
	seq, err := r.awaitFrame(ctx, after)
	if err != nil {
		return Transcript{}, err
	}
	f, err := r.loadFrame(ctx, now, Params{})
	if err != nil {
		return Transcript{}, fmt.Errorf("load frame: %w", err)
	}
	tickets := make([]derive.Ticket, len(f.snap.Entries))
	for i, e := range f.snap.Entries {
		tickets[i] = e.Ticket
	}
	url, err := ResolveTicket(tickets, ref)
	switch {
	case errors.Is(err, ErrNoTicket):
		return Transcript{}, apperr.NotFound(err.Error())
	case errors.Is(err, ErrAmbiguousTicket):
		return Transcript{}, apperr.Conflict(err.Error())
	case err != nil:
		return Transcript{}, err
	}
	session, err := ParseSessionRef(url)
	if err != nil {
		return Transcript{}, apperr.NotFound(err.Error())
	}
	out, err := r.Transcript(ctx, now, session)
	if err != nil {
		return Transcript{}, err
	}
	out.Seq = seq
	return out, nil
}

func (r *Reader) Transcript(ctx context.Context, now time.Time, ref SessionRef) (Transcript, error) {
	board, row, _, err := r.readSessionRow(ctx, now, ref)
	if err != nil {
		return Transcript{}, err
	}
	runs, err := r.reconcile.TicketRuns(ctx, row.URL)
	if err != nil {
		return Transcript{}, fmt.Errorf("load ticket runs: %w", err)
	}
	factor := board.spent.Fits[agentlog.SevenDay].Factor
	out := Transcript{Runs: make([]TranscriptRun, len(runs))}
	for i, run := range runs {
		tr := TranscriptRun{Index: i + 1, Kind: run.Kind, End: runEnd(run, row.Alive && i == len(runs)-1)}
		if run.Metrics.IsSome() && run.Metrics.Unwrap().Wall.IsSome() {
			tr.Minutes = int(run.Metrics.Unwrap().Wall.Unwrap().Round(time.Minute) / time.Minute)
		}
		if run.Cost.IsSome() {
			tr.SpendPct = spend.PctWeek(run.Cost.Unwrap(), factor)
			out.SpendPct += tr.SpendPct
		}
		if tr.Turns, err = runTurns(run, tr.End); err != nil {
			return Transcript{}, err
		}
		out.Runs[i] = tr
	}
	for i := len(runs) - 1; i >= 0 && out.Ctx == nil; i-- {
		out.Ctx = lastContext(runs[i].LogPath)
	}
	return out, nil
}

func runEnd(run reconcile.TicketRun, alive bool) RunEnd {
	switch {
	case alive || !run.Ended:
		return RunEndRunning
	case run.Outcome == derive.OutcomeAsked.String():
		return RunEndWaitingOnYou
	case run.Outcome == derive.OutcomeFailed.String() || run.Outcome == derive.OutcomeCutFailed.String():
		return RunEndExitedFailed
	}
	return RunEndExitedOK
}

func runTurns(run reconcile.TicketRun, end RunEnd) ([]Turn, error) {
	turns := []Turn{}
	if note := strings.TrimSpace(run.Message); run.Kind == derive.RunKindFollowUp && note != "" {
		turns = append(turns, Turn{Who: TurnYou, Body: note})
	} else if run.Prompt != "" {
		turns = append(turns, Turn{Who: TurnYou, Body: run.Prompt})
	}
	data, err := os.ReadFile(run.LogPath)
	if err != nil && run.LogPath != "" && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read log of run %d: %w", run.ID, err)
	}
	if err == nil {
		parsed, err := agentlog.Parse(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("parse log of run %d: %w", run.ID, err)
		}
		for _, phase := range parsed.Phases {
			for _, e := range phase.Events {
				turns = append(turns, eventTurn(e))
			}
		}
	}
	if end == RunEndExitedFailed {
		turns = append(turns, Turn{Who: TurnFail, Body: "run failed"})
	}
	return turns, nil
}

func eventTurn(e agentlog.Event) Turn {
	body := strings.TrimSpace(e.Tool + " " + e.Detail)
	switch {
	case transcripts.FailedEvent(e):
		return Turn{Who: TurnFail, Body: body}
	case e.Kind == agentlog.Say:
		return Turn{Who: TurnAgent, Body: e.Detail}
	}
	return Turn{Who: TurnTool, Body: body}
}

func lastContext(logPath string) *agentlog.ContextUse {
	metrics, err := agentlog.ParseMetrics(logPath)
	if err != nil {
		return nil
	}
	use, ok := agentlog.LastContext(metrics.Requests).Get()
	if !ok {
		return nil
	}
	return &use
}
