package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
)

type RunSession struct {
	StartNew bool
	JoinID   string
	Message  string
}

type RunDetails struct {
	SessionID string
	Message   string
	Outcome   option.Option[derive.Outcome]
}

func (s *Store) RunDetails(ctx context.Context, id derive.RunID) (RunDetails, error) {
	row, err := s.q.RunDetails(ctx, int64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return RunDetails{}, fmt.Errorf("run %d: %w", id, ErrNotFound)
	}
	if err != nil {
		return RunDetails{}, fmt.Errorf("read run %d: %w", id, err)
	}
	outcome, err := parseOutcome(nullIfEmpty(row.Outcome))
	if err != nil {
		return RunDetails{}, fmt.Errorf("read run %d: %w", id, err)
	}
	return RunDetails{SessionID: row.SessionID, Message: row.Message, Outcome: outcome}, nil
}

func (s *Store) InsertSessionRunSkeleton(
	ctx context.Context, r RunSkeleton,
) (runID derive.RunID, sessionID string, err error) {
	model, effort := choiceColumns(r.Choice)
	row, err := s.q.InsertRunSkeleton(ctx, sqlc.InsertRunSkeletonParams{
		Model:            model,
		Effort:           effort,
		TicketID:         notNull(r.Ticket),
		Kind:             string(r.Kind),
		BaselineSHA:      notNull(r.BaselineSHA),
		PromptHash:       notNull(r.PromptHash),
		Step:             string(r.Step),
		Workflow:         r.Workflow.Name,
		WorkflowRevision: int32(r.Workflow.Revision),
		NewSession:       r.Session.StartNew,
		SessionID:        nullIfEmpty(r.Session.JoinID),
		Message:          nullIfEmpty(r.Session.Message),
		InputKind:        string(r.Input.Kind),
		InputKey:         r.Input.Key,
		LaunchID:         sql.NullInt64{Int64: r.LaunchID, Valid: r.LaunchID != 0},
		Round:            int32(r.Round),
		CauseKind:        nullIfEmpty(string(r.Cause.Kind)),
		CauseStep:        nullIfEmpty(string(r.Cause.Step)),
		CauseVerdict:     nullIfEmpty(string(r.Cause.Verdict)),
	})
	if err != nil {
		return 0, "", fmt.Errorf("insert run skeleton for %s: %w", r.Ticket, err)
	}
	return derive.RunID(row.ID), row.SessionID, nil
}

func (s *Store) RecordSpawn(ctx context.Context, sp Spawn) error {
	n, err := s.q.RecordSpawn(ctx, sqlc.RecordSpawnParams{
		Pgid:          sql.NullInt64{Int64: int64(sp.Pgid), Valid: true},
		ProcStartedAt: notNullTime(sp.StartedAt.UTC()),
		LogPath:       notNull(sp.LogPath),
		ID:            int64(sp.RunID),
	})
	return matchedRow(n, err, fmt.Sprintf("record spawn for run %d", sp.RunID))
}

func (s *Store) RecordPrompt(ctx context.Context, runID derive.RunID, prompt string) error {
	n, err := s.q.RecordPrompt(ctx, sqlc.RecordPromptParams{Prompt: notNull(prompt), ID: int64(runID)})
	return matchedRow(n, err, fmt.Sprintf("record prompt for run %d", runID))
}

func (s *Store) RecordDisposition(ctx context.Context, d Disposition) error {
	var metricsParam json.RawMessage
	if d.Metrics.IsSome() {
		raw, err := json.Marshal(d.Metrics.Unwrap())
		if err != nil {
			return fmt.Errorf("encode metrics for run %d: %w", d.RunID, err)
		}
		metricsParam = raw
	}
	n, err := s.q.RecordDisposition(ctx, sqlc.RecordDispositionParams{
		Metrics:       metricsParam,
		Outcome:       notNull(d.Outcome.String()),
		ExitCode:      nullInt(d.ExitCode),
		EndedAt:       notNullTime(d.EndedAt.UTC()),
		CostUsd:       nullFloat(d.Cost),
		LastMessage:   nullString(d.LastMessage),
		ID:            int64(d.RunID),
		IntentOutcome: notNull(string(derive.OutcomeIntent(d.Outcome))),
		Commits:       int32(d.Commits),
		Skipped:       d.Skipped,
		Verdict:       nullIfEmpty(string(d.Verdict.UnwrapOr(""))),
	})
	return matchedRow(n, err, fmt.Sprintf("record disposition for run %d", d.RunID))
}

func (s *Store) RecordQuestion(ctx context.Context, runID derive.RunID, question string) error {
	n, err := s.q.RecordQuestion(ctx, sqlc.RecordQuestionParams{Question: notNull(question), ID: int64(runID)})
	return matchedRow(n, err, fmt.Sprintf("record question for run %d", runID))
}

// InsertCutFailedRun records a run that never got a worktree, baseline or process.
func (s *Store) InsertCutFailedRun(ctx context.Context, r RunSkeleton, at time.Time) (derive.RunID, error) {
	id, err := s.q.InsertCutFailedRun(ctx, sqlc.InsertCutFailedRunParams{
		TicketID:         notNull(r.Ticket),
		PromptHash:       notNull(r.PromptHash),
		Step:             string(r.Step),
		Workflow:         r.Workflow.Name,
		WorkflowRevision: int32(r.Workflow.Revision),
		Outcome:          notNull(derive.OutcomeCutFailed.String()),
		EndedAt:          notNullTime(at.UTC()),
	})
	if err != nil {
		return 0, fmt.Errorf("insert cut-failed run for %s: %w", r.Ticket, err)
	}
	return derive.RunID(id), nil
}

type PendingRun = derive.PendingRun

func (s *Store) PassRuns(ctx context.Context) (map[derive.TicketURL][]workflow.StepRun, error) {
	rows, err := s.q.ListPassRuns(ctx)
	if err != nil {
		return nil, fmt.Errorf("select pass runs: %w", err)
	}
	passes := map[derive.TicketURL][]workflow.StepRun{}
	for _, row := range rows {
		url := derive.TicketURL(row.TicketID)
		input := row.InputKind
		if prior := passes[url]; input == "" && len(prior) > 0 {
			input = string(prior[len(prior)-1].Cause.Input)
		}
		run := workflow.StepRun{
			ID: derive.RunID(row.ID), Step: workflow.StepName(row.Step),
			Evidence: workflow.StepEvidence{
				ExitCode: optInt(row.ExitCode), Commits: int(row.Commits), Handoff: optString(row.LastMessage),
				Asked: row.Asked, Skipped: row.Skipped, Reported: verdictOf(row.Verdict),
			},
			Input: workflow.InputKind(row.InputKind), InputKey: row.InputKey,
			Session: row.SessionID, Baseline: row.BaselineSHA,
			Cause: causeOf(row.CauseKind, row.CauseStep, row.CauseVerdict, input),
		}
		passes[url] = append(passes[url], run)
	}
	return passes, nil
}

func verdictOf(s string) option.Option[workflow.Verdict] {
	if s == "" {
		return option.None[workflow.Verdict]()
	}
	return option.Some(workflow.Verdict(s))
}

// PendingRunsAwaitingDisposition excludes runs without a process or with an outcome.
func (s *Store) PendingRunsAwaitingDisposition(ctx context.Context) ([]PendingRun, error) {
	rows, err := s.q.PendingRunsAwaitingDisposition(ctx)
	if err != nil {
		return nil, fmt.Errorf("select pending runs: %w", err)
	}

	var pending []PendingRun
	for _, row := range rows {
		kind, err := derive.ParseRunKind(row.Kind)
		if err != nil {
			return nil, fmt.Errorf("read runs.kind of run %d: %w", row.ID, err)
		}
		p := PendingRun{
			ID: row.ID, TicketID: row.TicketID.String, Kind: kind, Pgid: int(row.Pgid.Int64),
			ProcStartedAt: row.ProcStartedAt.Time,
		}
		p.BaselineSHA, p.LogPath = row.BaselineSHA.String, row.LogPath.String
		p.Step = workflow.StepName(row.Step)
		p.Workflow = workflow.Ref{Name: row.Workflow, Revision: int(row.WorkflowRevision)}
		pending = append(pending, p)
	}
	return pending, nil
}

// LatestRunsByTicket selects the highest run ID per ticket.
func (s *Store) LatestRunsByTicket(ctx context.Context) (map[derive.TicketURL]derive.RunSummary, error) {
	rows, err := s.q.ListLatestRunsByTicket(ctx)
	if err != nil {
		return nil, fmt.Errorf("select latest runs: %w", err)
	}

	summaries := map[derive.TicketURL]derive.RunSummary{}
	for _, row := range rows {
		kind, err := derive.ParseRunKind(row.Kind)
		if err != nil {
			return nil, fmt.Errorf("read runs.kind of run %d: %w", row.ID, err)
		}
		outcome, err := parseOutcome(row.Outcome)
		if err != nil {
			return nil, fmt.Errorf("read run %d: %w", row.ID, err)
		}
		summary := derive.RunSummary{
			ID: derive.RunID(row.ID), Kind: kind, Pgid: optInt(row.Pgid),
			ProcStartedAt: optTime(row.ProcStartedAt), EndedAt: optTime(row.EndedAt),
			ExitCode: optInt(row.ExitCode), Outcome: outcome,
		}
		summary.BaselineSHA, summary.LogPath = derive.SHA(row.BaselineSHA.String), row.LogPath.String
		summary.PromptHash = row.PromptHash.String
		summary.Question = row.Question.String
		summary.Step = workflow.StepName(row.Step)
		summary.Workflow = workflow.Ref{Name: row.Workflow, Revision: int(row.WorkflowRevision)}
		if err := json.Unmarshal([]byte(row.InFlight), &summary.InFlight); err != nil {
			return nil, fmt.Errorf("decode in-flight tasks of run %d: %w", row.ID, err)
		}
		summaries[derive.TicketURL(row.TicketID)] = summary
	}
	return summaries, nil
}

func (s *Store) Queue(ctx context.Context, v VerbRequest) (int64, error) {
	return queueVerbIntent(ctx, s.q, v)
}

func queueVerbIntent(ctx context.Context, q *sqlc.Queries, v VerbRequest) (int64, error) {
	var encoded []byte
	if v.Payload != "" {
		var err error
		encoded, err = json.Marshal(v.Payload)
		if err != nil {
			return 0, fmt.Errorf("encode %s intent payload for %s: %w", v.Verb, v.Ticket, err)
		}
	}
	return queueIntent(ctx, q, v.At, v.Ticket, string(v.Verb), encoded, v.HoldUntil, v.QueuedBy)
}

func queueIntent(
	ctx context.Context, q *sqlc.Queries, at time.Time, ticket, verb string, raw []byte, hold time.Time,
	queuedBy derive.QueuedBy,
) (int64, error) {
	if queuedBy == "" {
		queuedBy = derive.QueuedByOwner
	}
	id, err := q.QueueVerbIntent(ctx, sqlc.QueueVerbIntentParams{
		At:        at.UTC(),
		TicketID:  ticket,
		Verb:      verb,
		Payload:   raw,
		HoldUntil: nullTime(hold),
		QueuedBy:  string(queuedBy),
	})
	if err != nil {
		return 0, fmt.Errorf("queue %s intent for %s: %w", verb, ticket, err)
	}
	return id, nil
}

func (s *Store) IntentConsumed(ctx context.Context, id int64) (bool, error) {
	consumed, err := s.q.IntentConsumed(ctx, id)
	if err != nil {
		return false, fmt.Errorf("select intent %d consumed: %w", id, err)
	}
	return consumed, nil
}

// PendingIntents returns unconsumed intents for a verb in creation order.
func (s *Store) PendingIntents(ctx context.Context, verb derive.Verb) ([]derive.Intent, error) {
	rows, err := s.q.PendingVerbIntents(ctx, string(verb))
	if err != nil {
		return nil, fmt.Errorf("select %s intents: %w", verb, err)
	}

	intents := make([]derive.Intent, 0, len(rows))
	for _, row := range rows {
		payload, err := decodeIntentPayload(verb, row.TicketID, row.Payload)
		if err != nil {
			return nil, err
		}
		intents = append(intents, derive.Intent{
			ID: row.ID, Ticket: derive.TicketURL(row.TicketID), Verb: verb, Payload: payload, HoldUntil: row.HoldUntil.Time,
		})
	}
	return intents, nil
}

func decodeIntentPayload(verb derive.Verb, ticket string, raw []byte) (string, error) {
	if verb == derive.VerbLaunch {
		return string(raw), nil
	}
	var payload string
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("decode %s intent payload for %s: %w", verb, ticket, err)
	}
	return payload, nil
}

func (s *Store) PendingIntentsByTicket(ctx context.Context) (map[derive.TicketURL][]derive.Intent, error) {
	rows, err := s.q.PendingIntents(ctx)
	if err != nil {
		return nil, fmt.Errorf("select pending intents: %w", err)
	}
	byTicket := map[derive.TicketURL][]derive.Intent{}
	for _, row := range rows {
		verb := derive.Verb(row.Verb)
		payload, err := decodeIntentPayload(verb, row.TicketID, row.Payload)
		if err != nil {
			return nil, err
		}
		url := derive.TicketURL(row.TicketID)
		byTicket[url] = append(byTicket[url], derive.Intent{
			ID: row.ID, Ticket: url, Verb: verb, Payload: payload, HoldUntil: row.HoldUntil.Time,
		})
	}
	return byTicket, nil
}

var ErrIntentTooLate = errors.New("store: intent past its hold")

func (s *Store) WithdrawHeld(ctx context.Context, id int64, now time.Time) error {
	n, err := s.q.WithdrawHeldIntent(ctx, sqlc.WithdrawHeldIntentParams{ID: id, Now: notNullTime(now.UTC())})
	if err != nil {
		return fmt.Errorf("withdraw intent %d: %w", id, err)
	}
	if n == 0 {
		return fmt.Errorf("withdraw intent %d: %w", id, ErrIntentTooLate)
	}
	return nil
}

func (s *Store) Consume(ctx context.Context, id int64, c Consumption) error {
	at := notNullTime(c.At.UTC())
	params := sqlc.ConsumeVerbIntentParams{ConsumedAt: at, ID: id}
	if c.Outcome != derive.IntentInProgress {
		params.Outcome = notNull(string(c.Outcome))
		params.FinishedAt = at
	}
	if c.Detail != "" {
		params.Detail = notNull(c.Detail)
	}
	if c.Run.IsSome() {
		params.RunID = sql.NullInt64{Int64: int64(c.Run.Unwrap()), Valid: true}
	}
	if c.TicketState != derive.StateUnknown {
		params.TicketState = notNull(c.TicketState.String())
	}
	n, err := s.q.ConsumeVerbIntent(ctx, params)
	return matchedRow(n, err, fmt.Sprintf("consume intent %d", id))
}

func (s *Store) IntentHistory(ctx context.Context, since time.Time) ([]derive.IntentRecord, error) {
	rows, err := s.q.IntentHistory(ctx, since.UTC())
	if err != nil {
		return nil, fmt.Errorf("select intent history: %w", err)
	}
	var records []derive.IntentRecord
	for _, row := range rows {
		verb, err := derive.ParseVerb(row.Verb)
		if err != nil {
			return nil, fmt.Errorf("decode verb of intent %d: %w", row.ID, err)
		}
		if !verb.IsRowVerb() {
			continue
		}
		rec, err := intentRecord(row, verb)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, nil
}

func (s *Store) LatestRowIntents(ctx context.Context) (map[derive.TicketURL]derive.IntentRecord, error) {
	var verbs []string
	for _, verb := range derive.AllVerbs() {
		if verb.IsRowVerb() {
			verbs = append(verbs, string(verb))
		}
	}
	rows, err := s.q.LatestRowIntents(ctx, strings.Join(verbs, ","))
	if err != nil {
		return nil, fmt.Errorf("select latest row intents: %w", err)
	}
	latest := make(map[derive.TicketURL]derive.IntentRecord, len(rows))
	for _, row := range rows {
		verb, err := derive.ParseVerb(row.Verb)
		if err != nil {
			return nil, fmt.Errorf("decode verb of intent %d: %w", row.ID, err)
		}
		rec, err := intentRecord(sqlc.IntentHistoryRow(row), verb)
		if err != nil {
			return nil, err
		}
		latest[rec.Ticket] = rec
	}
	return latest, nil
}

func intentRecord(row sqlc.IntentHistoryRow, verb derive.Verb) (derive.IntentRecord, error) {
	rec := derive.IntentRecord{
		ID: row.ID, Ticket: derive.TicketURL(row.TicketID), Verb: verb, QueuedBy: derive.QueuedBy(row.QueuedBy),
		At: row.At, HoldUntil: row.HoldUntil.Time, ConsumedAt: optTime(row.ConsumedAt),
		FinishedAt: optTime(row.FinishedAt), Outcome: derive.IntentOutcome(row.Outcome), Detail: row.Detail,
	}
	if row.RunID.Valid {
		rec.Run = option.Some(derive.RunID(row.RunID.Int64))
	}
	if row.TicketState != "" {
		var err error
		if rec.TicketState, err = derive.ParseState(row.TicketState); err != nil {
			return derive.IntentRecord{}, fmt.Errorf("decode state of intent %d: %w", row.ID, err)
		}
	}
	return rec, nil
}

type SessionRun struct {
	ID       int64
	LogPath  string
	Message  string
	Question string
	Prompt   string
	Step     workflow.StepName
	Model    string
	Outcome  string
	Cost     option.Option[float64]
	Metrics  option.Option[harness.RunMetrics]
	Started  option.Option[time.Time]
}

func (s *Store) SessionRunsForTicket(ctx context.Context, ticketID string) ([]SessionRun, error) {
	rows, err := s.q.LatestSessionRuns(ctx, notNull(ticketID))
	if err != nil {
		return nil, fmt.Errorf("select session runs for %s: %w", ticketID, err)
	}
	runs := make([]SessionRun, len(rows))
	for i, row := range rows {
		run := SessionRun{
			ID: row.ID, LogPath: row.LogPath, Message: row.Message, Question: row.Question,
			Prompt: row.Prompt, Step: workflow.StepName(row.Step), Model: row.Model, Outcome: row.Outcome,
			Cost: optFloat(row.CostUsd), Metrics: option.None[harness.RunMetrics](),
			Started: option.None[time.Time](),
		}
		if row.ProcStartedAt.Valid {
			run.Started = option.Some(row.ProcStartedAt.Time)
		}
		if string(row.Metrics) != "null" {
			var m harness.RunMetrics
			if err := json.Unmarshal(row.Metrics, &m); err != nil {
				return nil, fmt.Errorf("decode metrics of run %d: %w", row.ID, err)
			}
			run.Metrics = option.Some(m)
		}
		runs[i] = run
	}
	return runs, nil
}

type TraceRun struct {
	ID       int64
	Step     string
	Workflow string
	Revision int
	Round    int
	LaunchID int64
	Verdict  string
	Cost     option.Option[float64]
	Started  time.Time
	Ended    option.Option[time.Time]
	Cause    workflow.Cause
}

func causeOf(kind, step, verdict, input string) workflow.Cause {
	c := workflow.Cause{Kind: workflow.CauseKind(kind), Step: workflow.StepName(step), Verdict: workflow.Verdict(verdict)}
	if c.Kind == workflow.CauseInput {
		c.Input = workflow.InputKind(input)
	}
	return c
}

func (s *Store) TraceRuns(ctx context.Context, ticketID string) ([]TraceRun, error) {
	rows, err := s.q.TraceRuns(ctx, notNull(ticketID))
	if err != nil {
		return nil, fmt.Errorf("select trace runs for %s: %w", ticketID, err)
	}
	runs := make([]TraceRun, len(rows))
	for i, row := range rows {
		input := row.InputKind
		if input == "" && i > 0 {
			input = string(runs[i-1].Cause.Input)
		}
		runs[i] = TraceRun{
			ID: row.ID, Step: row.Step, Workflow: row.Workflow, Revision: int(row.WorkflowRevision),
			Round: int(row.Round), LaunchID: row.LaunchID, Verdict: row.Verdict,
			Cost: optFloat(row.CostUsd), Started: row.ProcStartedAt.Time, Ended: optTime(row.EndedAt),
			Cause: causeOf(row.CauseKind, row.CauseStep, row.CauseVerdict, input),
		}
	}
	return runs, nil
}

type TicketRun struct {
	ID      int64
	Kind    derive.RunKind
	LogPath string
	Message string
	Prompt  string
	Outcome string
	Ended   bool
	Cost    option.Option[float64]
	Metrics option.Option[harness.RunMetrics]
}

func (s *Store) TicketRuns(ctx context.Context, ticketID string) ([]TicketRun, error) {
	rows, err := s.q.TicketRuns(ctx, notNull(ticketID))
	if err != nil {
		return nil, fmt.Errorf("select runs for %s: %w", ticketID, err)
	}
	runs := make([]TicketRun, len(rows))
	for i, row := range rows {
		kind, err := derive.ParseRunKind(row.Kind)
		if err != nil {
			return nil, fmt.Errorf("read run %d: %w", row.ID, err)
		}
		run := TicketRun{
			ID: row.ID, Kind: kind, LogPath: row.LogPath, Message: row.Message, Prompt: row.Prompt,
			Outcome: row.Outcome, Ended: row.Ended, Cost: optFloat(row.CostUsd), Metrics: option.None[harness.RunMetrics](),
		}
		if string(row.Metrics) != "null" {
			var m harness.RunMetrics
			if err := json.Unmarshal(row.Metrics, &m); err != nil {
				return nil, fmt.Errorf("decode metrics of run %d: %w", row.ID, err)
			}
			run.Metrics = option.Some(m)
		}
		runs[i] = run
	}
	return runs, nil
}

func (s *Store) LatestRunLog(ctx context.Context, ticketURL string) (path string, ended bool, err error) {
	row, err := s.q.LatestRunLog(ctx, notNull(ticketURL))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "", false, fmt.Errorf("run of %s: %w", ticketURL, ErrNotFound)
	case err != nil:
		return "", false, fmt.Errorf("select latest run log for %s: %w", ticketURL, err)
	default:
		return row.LogPath.String, row.EndedAt.Valid, nil
	}
}
