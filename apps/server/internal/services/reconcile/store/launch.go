package store

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
)

const (
	maxLaunchMemberships = 5000
	maxLaunchStepChoices = 10 * maxLaunchMemberships
)

type launchPayload struct {
	PromptHash string                `json:"prompt_hash"`
	Group      string                `json:"group"`
	Context    string                `json:"context"`
	Choice     workflow.AgentChoice  `json:"choice,omitzero"`
	Choices    []workflow.StepChoice `json:"choices,omitempty"`
	Workflow   string                `json:"workflow"`
	Revision   int                   `json:"workflow_revision"`
}

func choiceColumns(c workflow.AgentChoice) (model, effort sql.NullString) {
	effort = sql.NullString{String: string(c.Effort.UnwrapOr("")), Valid: c.Effort.IsSome()}
	return nullIfEmpty(c.Model), effort
}

func choiceFrom(model, effort sql.NullString) workflow.AgentChoice {
	choice := workflow.AgentChoice{Model: model.String, Effort: option.None[workflow.Effort]()}
	if effort.Valid {
		choice.Effort = option.Some(workflow.Effort(effort.String))
	}
	return choice
}

func (s *Store) QueueLaunch(ctx context.Context, l LaunchRequest) error {
	payload, err := json.Marshal(launchPayload{
		PromptHash: l.PromptHash, Group: l.Group, Context: l.Context, Choices: l.Choices,
		Workflow: l.Workflow.Name, Revision: l.Workflow.Revision,
	})
	if err != nil {
		return fmt.Errorf("encode launch intent payload for %s: %w", l.Ticket, err)
	}
	_, err = queueIntent(ctx, s.q, l.At, l.Ticket, string(derive.VerbLaunch), payload, time.Time{}, derive.QueuedByOwner)
	return err
}

// ApplyLaunches groups unconsumed launch intents and marks them consumed atomically.
func (s *Store) ApplyLaunches(ctx context.Context, now time.Time) error {
	return s.inTx(ctx, func(q *sqlc.Queries) error {
		nowUTC := now.UTC()
		groups, order, err := claimLaunchIntents(ctx, q, nowUTC)
		if err != nil {
			return err
		}

		for _, group := range order {
			if err := insertLaunch(ctx, q, nowUTC, groups[group]); err != nil {
				return fmt.Errorf("apply launch group %s: %w", group, err)
			}
		}
		return nil
	})
}

type pendingIntent struct {
	id         int64
	ticketID   string
	promptHash string
	context    string
	choice     workflow.AgentChoice
	choices    []workflow.StepChoice
	workflow   workflow.Ref
}

func claimLaunchIntents(
	ctx context.Context, q *sqlc.Queries, at time.Time,
) (map[string][]pendingIntent, []string, error) {
	rows, err := q.ClaimLaunchIntents(ctx, notNullTime(at))
	if err != nil {
		return nil, nil, fmt.Errorf("claim launch intents: %w", err)
	}
	slices.SortFunc(rows, func(a, b sqlc.ClaimLaunchIntentsRow) int { return cmp.Compare(a.ID, b.ID) })

	groups := map[string][]pendingIntent{}
	var order []string
	for _, row := range rows {
		var payload launchPayload
		if err := json.Unmarshal(row.Payload, &payload); err != nil {
			return nil, nil, fmt.Errorf("decode launch intent payload for %s: %w", row.TicketID, err)
		}
		if _, seen := groups[payload.Group]; !seen {
			order = append(order, payload.Group)
		}
		groups[payload.Group] = append(groups[payload.Group],
			pendingIntent{
				id: row.ID, ticketID: row.TicketID, promptHash: payload.PromptHash,
				context: payload.Context, choice: payload.Choice, choices: payload.Choices,
				workflow: workflow.Ref{Name: payload.Workflow, Revision: payload.Revision},
			})
	}
	return groups, order, nil
}

func insertLaunch(ctx context.Context, q *sqlc.Queries, at time.Time, members []pendingIntent) error {
	model, effort := choiceColumns(members[0].choice)
	ref := members[0].workflow
	launchID, err := q.InsertLaunch(ctx, sqlc.InsertLaunchParams{
		CreatedAt: at, Context: members[0].context, Model: model, Effort: effort,
		Workflow: ref.Name, WorkflowRevision: int32(ref.Revision),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return refuseLaunch(ctx, q, at, members)
	}
	if err != nil {
		return fmt.Errorf("insert launch: %w", err)
	}

	type memberRow struct {
		TicketID   string `json:"ticket_id"`
		PromptHash string `json:"prompt_hash"`
	}
	rows := make([]memberRow, len(members))
	for i, m := range members {
		rows[i] = memberRow{TicketID: m.ticketID, PromptHash: m.promptHash}
	}
	encodedTickets, err := encodeJSON("launch tickets", rows)
	if err != nil {
		return err
	}
	if err := q.InsertLaunchTickets(ctx, sqlc.InsertLaunchTicketsParams{
		LaunchID: launchID, Tickets: encodedTickets,
	}); err != nil {
		return fmt.Errorf("insert %d launch tickets: %w", len(members), err)
	}

	if err := insertStepChoices(ctx, q, launchID, members[0].choices); err != nil {
		return err
	}

	detail := fmt.Sprintf("launch %d authorised with %d member(s)", launchID, len(members))
	if err := q.InsertLaunchEvent(ctx, sqlc.InsertLaunchEventParams{At: at, Detail: detail}); err != nil {
		return fmt.Errorf("append launch event: %w", err)
	}
	return nil
}

func insertStepChoices(ctx context.Context, q *sqlc.Queries, launchID int64, choices []workflow.StepChoice) error {
	if len(choices) == 0 {
		return nil
	}
	type choiceRow struct {
		Step   workflow.StepName `json:"step"`
		Model  string            `json:"model"`
		Effort workflow.Effort   `json:"effort"`
	}
	rows := make([]choiceRow, len(choices))
	for i, c := range choices {
		rows[i] = choiceRow{Step: c.Step, Model: c.Choice.Model, Effort: c.Choice.Effort.UnwrapOr("")}
	}
	encoded, err := encodeJSON("launch step choices", rows)
	if err != nil {
		return err
	}
	if err := q.InsertLaunchStepChoices(ctx, sqlc.InsertLaunchStepChoicesParams{
		LaunchID: launchID, Choices: encoded,
	}); err != nil {
		return fmt.Errorf("insert %d launch step choices: %w", len(choices), err)
	}
	return nil
}

func (s *Store) stepChoices(ctx context.Context) (map[int64][]workflow.StepChoice, error) {
	rows, err := s.q.ListLaunchStepChoices(ctx, maxLaunchStepChoices)
	if err != nil {
		return nil, fmt.Errorf("select launch step choices: %w", err)
	}
	out := map[int64][]workflow.StepChoice{}
	for _, row := range rows {
		out[row.LaunchID] = append(out[row.LaunchID], workflow.StepChoice{
			Step:   workflow.StepName(row.Step),
			Choice: workflow.AgentChoice{Model: row.Model, Effort: option.Some(workflow.Effort(row.Effort))},
		})
	}
	return out, nil
}

func refuseLaunch(ctx context.Context, q *sqlc.Queries, at time.Time, members []pendingIntent) error {
	ref := members[0].workflow
	detail := fmt.Sprintf("launch refused: workflow %s r%d is not published; launch again to resolve afresh",
		ref.Name, ref.Revision)
	ids := make([]int64, len(members))
	for i, m := range members {
		ids[i] = m.id
	}
	encodedIDs, err := encodeJSON("refused launch intents", ids)
	if err != nil {
		return err
	}
	if err := q.RefuseLaunchIntents(ctx, sqlc.RefuseLaunchIntentsParams{
		Detail: notNull(detail), At: notNullTime(at), Ids: encodedIDs,
	}); err != nil {
		return fmt.Errorf("refuse %d launch intents: %w", len(members), err)
	}
	if err := q.InsertLaunchEvent(ctx, sqlc.InsertLaunchEventParams{At: at, Detail: detail}); err != nil {
		return fmt.Errorf("append launch refusal event: %w", err)
	}
	return nil
}

func (s *Store) launchMemberships(ctx context.Context) (map[derive.TicketURL]derive.LaunchTicket, error) {
	rows, err := s.q.ListLaunchTickets(ctx, maxLaunchMemberships)
	if err != nil {
		return nil, fmt.Errorf("select launch tickets: %w", err)
	}

	choices, err := s.stepChoices(ctx)
	if err != nil {
		return nil, err
	}

	memberships := map[derive.TicketURL]derive.LaunchTicket{}
	cancelled := map[derive.TicketURL]bool{}
	for _, row := range rows {
		if row.State == "cancelled" {
			cancelled[derive.TicketURL(row.TicketID)] = true
			continue
		}
		memberships[derive.TicketURL(row.TicketID)] = derive.LaunchTicket{
			LaunchID:   row.LaunchID,
			Tickets:    int(row.Tickets),
			PromptHash: row.PromptHash,
			Context:    row.Context,
			Choice:     choiceFrom(row.Model, row.Effort),
			Choices:    choices[row.LaunchID],
			Workflow:   workflow.Ref{Name: row.Workflow, Revision: int(row.WorkflowRevision)},
		}
	}
	for ticketID := range cancelled {
		if _, active := memberships[ticketID]; !active {
			memberships[ticketID] = derive.LaunchTicket{Cancelled: true}
		}
	}
	return memberships, nil
}

var ErrArmedDependent = errors.New("armed ticket depends on it")

type ArmedDependentError struct{ Ticket, Dependent string }

func (e *ArmedDependentError) Error() string {
	return fmt.Sprintf("disarm %s: %s: %v", e.Ticket, e.Dependent, ErrArmedDependent)
}

func (e *ArmedDependentError) Unwrap() error { return ErrArmedDependent }

func (s *Store) DisarmTicket(ctx context.Context, ticketID string) error {
	return s.inTx(ctx, func(q *sqlc.Queries) error {
		dependent, err := q.ArmedDependent(ctx, ticketID)
		if err == nil {
			return &ArmedDependentError{Ticket: ticketID, Dependent: dependent}
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("find armed dependent of %s: %w", ticketID, err)
		}
		if err := q.DisarmMember(ctx, ticketID); err != nil {
			return fmt.Errorf("disarm %s: %w", ticketID, err)
		}
		if err := q.CancelEmptyLaunches(ctx); err != nil {
			return fmt.Errorf("cancel empty launches: %w", err)
		}
		return nil
	})
}

func (s *Store) FeatureFirstLaunch(ctx context.Context, feature string) (time.Time, error) {
	at, err := s.q.FeatureFirstLaunch(ctx, feature)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, fmt.Errorf("launch of feature %q: %w", feature, ErrNotFound)
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("select first launch of feature %q: %w", feature, err)
	}
	return at, nil
}
