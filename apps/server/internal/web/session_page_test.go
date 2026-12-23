package web_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

const (
	sessionTicket = "https://github.com/acme/web/issues/1"
	failingRunURL = "https://github.com/acme/web/actions/runs/9/job/1"
)

type sessionRunOpts struct {
	Feature    string
	Kind       derive.RunKind
	Prompt     string
	KeepPrompt bool
	Alive      bool
	Pruned     bool
	Outcome    derive.Outcome

	LastMessage option.Option[string]
}

func sessionStore(t *testing.T, opts sessionRunOpts) (*storepkg.Store, string) {
	t.Helper()
	opts.Outcome = derive.OutcomePush
	return sessionStoreEnding(t, opts)
}

func sessionStoreEnding(t *testing.T, opts sessionRunOpts) (*storepkg.Store, string) {
	t.Helper()
	opts.Feature = "checkout"
	return sessionStoreInFeature(t, opts)
}

func sessionStoreInFeature(t *testing.T, opts sessionRunOpts) (*storepkg.Store, string) {
	t.Helper()
	ctx := t.Context()
	st := openStore(t)
	ticket := storepkg.Ticket{URL: sessionTicket, Repo: "acme/web", Branch: "cc-1", Feature: opts.Feature}
	reconciletest.Tickets(t, st, ticket)
	dir := t.TempDir()
	logPath := filepath.Join(dir, "1.jsonl")
	line := `{"type":"assistant","timestamp":"2026-08-20T12:00:01Z",` +
		`"message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"go test"}}]}}` + "\n"
	if err := os.WriteFile(logPath, []byte(line), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", logPath, err)
	}
	if opts.KeepPrompt {
		if err := os.WriteFile(filepath.Join(dir, "1.prompt"), []byte(opts.Prompt), 0o600); err != nil {
			t.Fatalf("WriteFile(1.prompt): %v", err)
		}
	}
	runID, _, err := st.InsertSessionRunSkeleton(ctx, storepkg.RunSkeleton{
		Ticket: sessionTicket, Kind: opts.Kind, PromptHash: "hash", Step: "implement",
		Session: storepkg.RunSession{StartNew: true}, Workflow: reconciletest.DefaultRef,
	})
	if err != nil {
		t.Fatalf("InsertRunSkeleton(%q): %v", sessionTicket, err)
	}
	if err := st.RecordSpawn(ctx, storepkg.Spawn{
		RunID: derive.RunID(runID), Pgid: 99, StartedAt: testNow, LogPath: logPath,
	}); err != nil {
		t.Fatalf("RecordSpawn(%d): %v", runID, err)
	}
	if opts.Pruned {
		if err := st.RecordPrompt(ctx, runID, opts.Prompt); err != nil {
			t.Fatalf("RecordPrompt(%d): %v", runID, err)
		}
	}
	if !opts.Alive {
		metrics := option.None[harness.RunMetrics]()
		if opts.Pruned {
			metrics = option.Some(harness.RunMetrics{Wall: option.Some(90 * time.Second), Turns: 3})
		}
		if err := st.RecordDisposition(ctx, storepkg.Disposition{
			RunID: derive.RunID(runID), Outcome: opts.Outcome, ExitCode: option.Some(0),
			Cost: option.None[float64](), EndedAt: testNow, LastMessage: opts.LastMessage, Metrics: metrics,
		}); err != nil {
			t.Fatalf("RecordDisposition(%d): %v", runID, err)
		}
	}
	if opts.Pruned {
		if err := os.Remove(logPath); err != nil {
			t.Fatalf("Remove(%q): %v", logPath, err)
		}
	}
	obs := derive.Observation{
		ObservedAt: testNow,
		Runs:       map[derive.TicketURL]derive.RunObservation{sessionTicket: {Alive: opts.Alive}},
	}
	if err := st.SaveObservation(ctx, obs); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	return st, line
}

func detailStore(t *testing.T, logPath string, startedAt, now time.Time) *storepkg.Store {
	t.Helper()

	ctx := t.Context()
	store := openStore(t)
	ticket := storepkg.Ticket{URL: "https://github.com/o/r/issues/76", Repo: "repo", Branch: "cc-76"}
	reconciletest.Tickets(t, store, ticket)
	reconciletest.Run(t, store, reconciletest.RunOpts{
		TicketURL: ticket.URL, Kind: "agent", BaselineSHA: "basesha1234", PromptHash: "hash-1",
		Pgid: 4242, StartedAt: startedAt, LogPath: logPath,
	})
	obs := derive.Observation{
		ObservedAt: now,
		Runs:       map[derive.TicketURL]derive.RunObservation{derive.TicketURL(ticket.URL): {Alive: true}},
		Worktrees:  map[derive.BranchRef]string{branchRef("repo", "cc-76"): "/repos/repo-cc-76"},
		PRs: map[derive.BranchRef]derive.PR{branchRef("repo", "cc-76"): {
			Number: 76, State: derive.Open, HeadRef: "cc-76",
			Checks: map[string]derive.CheckState{
				"unit":  {Status: "COMPLETED", Conclusion: "SUCCESS"},
				"build": {Status: "IN_PROGRESS", DetailsURL: "https://github.com/o/r/actions/runs/1"},
			},
		}},
	}
	if err := store.SaveObservation(ctx, obs); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	return store
}

func writeLog(t *testing.T, n int) string {
	t.Helper()

	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, `{"type":"assistant","timestamp":"2026-08-20T12:00:%02dZ",`+
			`"message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"step %d"}}]}}`+"\n",
			i%60, i)
	}
	return writeRunLog(t, b.String())
}

func protectedPushStore(t *testing.T, matches []delivery.PathMatch) *storepkg.Store {
	t.Helper()
	st, _ := sessionStoreEnding(t, sessionRunOpts{Kind: "agent", Prompt: "p", Outcome: derive.OutcomeFailed})
	if err := st.RecordPush(t.Context(), storepkg.Push{
		Ticket: sessionTicket, Tip: "tip", BaseSHA: "base", BaseBranch: "main", At: testNow, Protected: matches,
	}); err != nil {
		t.Fatalf("RecordPush(%q): %v", sessionTicket, err)
	}
	obs := derive.Observation{
		ObservedAt: testNow,
		PRs: map[derive.BranchRef]derive.PR{branchRef("acme/web", "cc-1"): {
			Number: 7, URL: "https://github.com/acme/web/pull/7", State: derive.Open,
		}},
		Runs: map[derive.TicketURL]derive.RunObservation{sessionTicket: {}},
	}
	if err := st.SaveObservation(t.Context(), obs); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	return st
}

func ciFailedStore(t *testing.T) *storepkg.Store {
	t.Helper()
	st, _ := sessionStoreEnding(t, sessionRunOpts{Kind: "agent", Prompt: "p", Outcome: derive.OutcomePush})
	if err := st.RecordPush(t.Context(), storepkg.Push{
		Ticket: sessionTicket, Tip: "tip", BaseSHA: "base", BaseBranch: "main", At: testNow,
	}); err != nil {
		t.Fatalf("RecordPush(%q): %v", sessionTicket, err)
	}
	obs := derive.Observation{
		ObservedAt: testNow,
		Runs:       map[derive.TicketURL]derive.RunObservation{sessionTicket: {}},
		PRs: map[derive.BranchRef]derive.PR{branchRef("acme/web", "cc-1"): {
			Number: 7, State: derive.Open, HeadOid: "tip", HeadRef: "cc-1",
			Checks: map[string]derive.CheckState{
				"unit": {Status: "COMPLETED", Conclusion: "SUCCESS"},
				"lint": {Status: "COMPLETED", Conclusion: "FAILURE", DetailsURL: failingRunURL},
			},
		}},
		BranchTips: map[derive.BranchRef]derive.SHA{branchRef("acme/web", derive.DefaultBaseBranch): "base"},
		Settings: map[string]derive.RepoSettings{"acme/web": {Checks: verdict.Predicate{AllOf: []verdict.Predicate{
			{Success: "unit"}, {Success: "lint"},
		}}}},
	}
	if err := st.SaveObservation(t.Context(), obs); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	return st
}

func insightsTicketStore(t *testing.T, now time.Time, merged bool) *storepkg.Store {
	t.Helper()
	const url = "https://github.com/acme/alpha/issues/7"
	st := openStore(t)
	reconciletest.FeatureTicket(t, st, url, "alpha", "feat-a")
	launch := reconciletest.FirstLaunch(t, st, url, now.Add(-3*time.Hour))
	id := reconciletest.Run(t, st, reconciletest.RunOpts{
		TicketURL: url, Kind: "agent", BaselineSHA: "deadbeef", PromptHash: "h", StartedAt: now.Add(-3 * time.Hour),
		LaunchID: launch,
	})
	running := storepkg.Event{
		At: now.Add(-3 * time.Hour), TicketURL: url, Kind: storepkg.EventStateEntered, Detail: "running: ",
	}
	if err := st.AppendEvent(t.Context(), running); err != nil {
		t.Fatalf("AppendEvent: %v", err)
	}
	err := st.RecordDisposition(t.Context(), storepkg.Disposition{
		RunID: derive.RunID(id), Outcome: derive.OutcomePush, Cost: option.Some(4.20),
		Metrics: option.Some(harness.RunMetrics{Input: 1000, Output: 500, Tools: map[string]int{"Bash": 7}}),
		EndedAt: now.Add(-2 * time.Hour),
	})
	if err != nil {
		t.Fatalf("RecordDisposition: %v", err)
	}
	if merged {
		reconciletest.Merged(t, st, url, now.Add(-time.Hour))
	}
	return st
}

func transcriptStore(t *testing.T, messages ...string) *storepkg.Store {
	t.Helper()
	ctx := t.Context()
	st := openStore(t)
	ticket := storepkg.Ticket{URL: sessionTicket, Repo: "acme/web", Branch: "cc-1", Feature: "checkout"}
	reconciletest.Tickets(t, st, ticket)
	dir := t.TempDir()
	session := storepkg.RunSession{StartNew: true}
	for i, message := range messages {
		kind := derive.RunKindFollowUp
		if i == 0 {
			kind = derive.RunKindAgent
		}
		session.Message = message
		logPath := filepath.Join(dir, fmt.Sprintf("%d.jsonl", i+1))
		line := fmt.Sprintf(`{"type":"assistant","timestamp":"2026-08-20T12:00:0%dZ",`+
			`"message":{"content":[{"type":"text","text":"turn %d answer"}]}}`+"\n", i+1, i+1)
		if err := os.WriteFile(logPath, []byte(line), 0o600); err != nil {
			t.Fatalf("WriteFile(%q): %v", logPath, err)
		}
		if i == 0 {
			if err := os.WriteFile(filepath.Join(dir, "1.prompt"), []byte("opening prompt"), 0o600); err != nil {
				t.Fatalf("WriteFile(1.prompt): %v", err)
			}
		}
		runID := reconciletest.Run(t, st, reconciletest.RunOpts{
			TicketURL: sessionTicket, Kind: kind, PromptHash: "hash", Session: session,
			Pgid: 99, StartedAt: testNow, LogPath: logPath,
			Outcome: option.Some(derive.OutcomePush), ExitCode: option.Some(0), EndedAt: testNow,
		})
		details, err := st.RunDetails(ctx, derive.RunID(runID))
		if err != nil {
			t.Fatalf("RunDetails(%d): %v", runID, err)
		}
		session = storepkg.RunSession{JoinID: details.SessionID}
	}
	obs := derive.Observation{ObservedAt: testNow, Runs: map[derive.TicketURL]derive.RunObservation{sessionTicket: {}}}
	if err := st.SaveObservation(ctx, obs); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	return st
}

func stackStore(t *testing.T) *storepkg.Store {
	t.Helper()
	ctx := t.Context()
	st := openStore(t)
	base := "https://github.com/acme/web/issues/"
	tickets := []storepkg.Ticket{
		{URL: base + "1", Repo: "acme/web", Branch: "cc-1", Feature: "checkout"},
		{URL: base + "2", Repo: "acme/web", Branch: "cc-2", Feature: "checkout", BlockedBy: []string{base + "1"}},
		{URL: base + "3", Repo: "acme/web", Branch: "cc-3", Feature: "checkout", BlockedBy: []string{base + "2"}},
		{URL: base + "4", Repo: "acme/web", Branch: "cc-4", Feature: "checkout", BlockedBy: []string{base + "2"}},
	}
	reconciletest.Tickets(t, st, tickets...)
	if err := st.SaveObservation(ctx, derive.Observation{ObservedAt: testNow}); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	return st
}

type sessionDoc struct {
	view.SessionPage
	Row struct {
		URL       string              `json:"url"`
		Repo      string              `json:"repo"`
		Feature   string              `json:"feature"`
		Branch    string              `json:"branch"`
		Detail    string              `json:"detail"`
		Worktree  string              `json:"worktree"`
		Glyph     derive.GlyphWord    `json:"glyph"`
		PRNumber  int                 `json:"pr_number"`
		BlockedBy []string            `json:"blocked_by"`
		RedChecks []workflow.RedCheck `json:"red_checks"`
		Checks    []struct {
			Name  string           `json:"name"`
			Glyph derive.GlyphWord `json:"glyph"`
		} `json:"checks"`
	} `json:"row"`
}

func getSession(t *testing.T, st *storepkg.Store, path string) (sessionDoc, string) {
	t.Helper()
	return getSessionAt(t, st, testNow, path)
}

func getSessionAt(t *testing.T, st *storepkg.Store, now time.Time, path string) (sessionDoc, string) {
	t.Helper()
	rec := do(t, newServer(st, now), http.MethodGet, "/api"+path, req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api%s status = %d, want 200: %s", path, rec.Code, rec.Body)
	}
	var page sessionDoc
	if err := json.Unmarshal([]byte(rec.Body), &page); err != nil {
		t.Fatalf("GET /api%s: decode: %v", path, err)
	}
	return page, rec.Body
}

func verbOf(page sessionDoc, verb derive.Verb) (view.VerbButton, bool) {
	i := slices.IndexFunc(page.Actions, func(b view.VerbButton) bool { return b.Verb == verb && b.Available })
	if i < 0 {
		return view.VerbButton{}, false
	}
	return page.Actions[i], true
}

func TestProtectedChanges(t *testing.T) {
	t.Parallel()

	matches := []delivery.PathMatch{{
		Path: ".github/ci.yml", Rule: ".github/**", Tier: delivery.TierProtected, Added: 3, Deleted: 1,
	}}

	t.Run("links the paths on the session page", func(t *testing.T) {
		t.Parallel()
		st := protectedPushStore(t, matches)

		page, _ := getSession(t, st, "/s/acme/web/1")
		sum := sha256.Sum256([]byte(".github/ci.yml"))
		want := []view.ProtectedLink{{
			PathMatch: matches[0],
			Href:      fmt.Sprintf("https://github.com/acme/web/pull/7/files#diff-%x", sum),
		}}
		if diff := cmp.Diff(want, page.ProtectedLinks); diff != "" {
			t.Errorf("GET /api/s/acme/web/1 protected links mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("lists nothing when the push touched no protected path", func(t *testing.T) {
		t.Parallel()
		st := protectedPushStore(t, nil)

		if page, _ := getSession(t, st, "/s/acme/web/1"); len(page.ProtectedLinks) != 0 {
			t.Errorf("GET /api/s/acme/web/1 protected links = %v, want none", page.ProtectedLinks)
		}
	})
}

func TestSessionPage(t *testing.T) {
	t.Parallel()

	t.Run("a live ticket has one live implement step and a prompt kept as given", func(t *testing.T) {
		t.Parallel()
		prompt := "Implement <b>#1</b>\n  & keep   spacing\n"
		st, _ := sessionStore(t, sessionRunOpts{Kind: derive.RunKindAgent, Prompt: prompt, KeepPrompt: true, Alive: true})
		page, _ := getSession(t, st, "/s/acme/web/1")

		if page.Row.Glyph != derive.GlyphRunning || !page.AgentRunning || !page.FollowUp {
			t.Errorf("row glyph = %q running = %t follow-up = %t, want a running ticket that takes a message",
				page.Row.Glyph, page.AgentRunning, page.FollowUp)
		}
		if len(page.Steps) != 1 || !page.Steps[0].Live || page.Steps[0].Step != "implement" ||
			page.Steps[0].Glyph != derive.GlyphRunning {
			t.Errorf("steps = %+v, want one live implement step", page.Steps)
		}
		if !page.Selected.IsSome() || page.Selected.Unwrap().RunID != page.Steps[0].RunID {
			t.Errorf("selected = %v, want the only step", page.Selected)
		}
		if !page.Prompt.Kept || page.Prompt.Text != prompt || !strings.HasPrefix(page.Prompt.Lead, "Implement <b>#1</b>") {
			t.Errorf("prompt = %+v, want the literal text and its lead", page.Prompt)
		}
		if page.Row.Repo != "acme/web" || page.Ref != "#1" || page.Row.Feature != "checkout" {
			t.Errorf("head = %q %q %q, want acme/web #1 checkout", page.Row.Repo, page.Ref, page.Row.Feature)
		}
		if page.TranscriptPath != "/s/acme/web/1" || page.RawPath != "/s/acme/web/1?log=raw" ||
			page.ChangesPath != "/s/acme/web/1/changes" || page.InsightsPath != "/s/acme/web/1?log=insights" {
			t.Errorf("tab paths = %q %q %q %q", page.TranscriptPath, page.RawPath, page.ChangesPath, page.InsightsPath)
		}
		if got := page.Turns[len(page.Turns)-1].Log.StreamPath; !strings.HasPrefix(got, "/api/ticket/") ||
			!strings.Contains(got, "/log?from=") {
			t.Errorf("stream path = %q, want the ticket's log stream", got)
		}
		defaultModel := view.Choice{Value: config.AgentModel, Label: "Sonnet 5.5"}
		if page.Model != config.AgentModel || !slices.Contains(page.Models, defaultModel) {
			t.Errorf("model = %q of %v, want the default agent model", page.Model, page.Models)
		}
		kill, ok := verbOf(page, derive.VerbKill)
		if !ok || kill.Pending || !strings.Contains(kill.Confirm.UnwrapOr(view.Confirm{}).Body, "kill on "+sessionTicket) {
			t.Errorf("kill = %+v, want an unqueued verb that asks to confirm", kill)
		}
		if _, ok := verbOf(page, derive.VerbReRun); ok {
			t.Error("a running session offers re-run")
		}
	})

	t.Run("a follow-up on a ccx/v2 ticket offers neither model nor effort", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStore(t, sessionRunOpts{Kind: derive.RunKindAgent})
		document := []byte("apiVersion: ccx/v2\nkind: Factory\nname: routed\nsteps:\n" +
			"  - name: implement\n    verdicts: [{name: done, to: done}]\n")
		applied, err := factory.New(cctest.Pool(st), time.Now).Apply(t.Context(), factory.ApplyInput{Document: document})
		if err != nil {
			t.Fatalf("Apply: %v", err)
		}
		reconciletest.Run(t, st, reconciletest.RunOpts{
			TicketURL: sessionTicket, Kind: derive.RunKindAgent, Step: "implement",
			Session: storepkg.RunSession{StartNew: true}, PromptHash: "hash",
			Workflow: workflow.Ref{Name: "routed", Revision: applied.Revision},
		})

		page, _ := getSession(t, st, "/s/acme/web/1")

		if page.Model != "" || page.Effort != "" || len(page.Models) != 0 || len(page.Efforts) != 0 {
			t.Errorf("composer = %q of %v, %q of %v, want no model or effort choice",
				page.Model, page.Models, page.Effort, page.Efforts)
		}
	})

	t.Run("a follow-up starts on the launch's choice for the messages step", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStore(t, sessionRunOpts{Kind: "agent"})
		chosen := workflow.AgentChoice{Model: "opus", Effort: option.Some(workflow.EffortHigh)}
		if err := st.QueueLaunch(t.Context(), storepkg.LaunchRequest{
			Ticket: sessionTicket, PromptHash: "hash", Group: "g", At: testNow, Workflow: reconciletest.DefaultRef,
			Choices: []workflow.StepChoice{{Step: "implement", Choice: chosen}},
		}); err != nil {
			t.Fatalf("QueueLaunch: %v", err)
		}
		if err := st.ApplyLaunches(t.Context(), testNow); err != nil {
			t.Fatalf("ApplyLaunches: %v", err)
		}

		page, _ := getSession(t, st, "/s/acme/web/1")
		if page.Model != "opus" || page.Effort != "high" {
			t.Errorf("follow-up defaults = %q %q, want opus high", page.Model, page.Effort)
		}
	})

	t.Run("a parked session carries its reason and offers re-run", func(t *testing.T) {
		t.Parallel()
		failed, _ := sessionStoreEnding(t, sessionRunOpts{
			Kind: "agent", Prompt: "p", KeepPrompt: true, Outcome: derive.OutcomeFailed,
		})
		page, _ := getSession(t, failed, "/s/acme/web/1")
		card, ok := page.Card.Get()
		parkedCard := ok && card.Tone == view.ToneAttention && card.Word == "Parked" &&
			strings.TrimSpace(card.Why) != ""
		if !parkedCard || page.AgentRunning {
			t.Errorf("parked card = %+v running = %t, want a parked card with a reason and no run",
				card, page.AgentRunning)
		}
		if rerun, ok := verbOf(page, derive.VerbReRun); !ok || rerun.Key != "r" {
			t.Errorf("re-run = %+v, want it keyed r", rerun)
		}

		running, _ := sessionStore(t, sessionRunOpts{Kind: "agent", Prompt: "p", KeepPrompt: true, Alive: true})
		if page, _ := getSession(t, running, "/s/acme/web/1?review=1"); page.Card.IsSome() || !page.Review {
			t.Errorf("running session card = %+v review = %t, want no card and review set", page.Card, page.Review)
		}
	})

	t.Run("says when the prompt was not kept", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStore(t, sessionRunOpts{Kind: "agent"})
		page, _ := getSession(t, st, "/s/acme/web/1")

		if page.Prompt.Kept || !page.HasLog {
			t.Errorf("prompt kept = %t log = %t, want a log but no kept prompt", page.Prompt.Kept, page.HasLog)
		}
	})

	t.Run("keeps the prompt and worked-for line after the log is pruned", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStore(t, sessionRunOpts{Kind: "agent", Prompt: "Implement the thing", Pruned: true})
		page, _ := getSession(t, st, "/s/acme/web/1")

		if !strings.Contains(page.Prompt.Text, "Implement the thing") {
			t.Errorf("prompt = %q, want the stored prompt", page.Prompt.Text)
		}
		if page.Worked.Label != "Worked for 1m 30s" || !strings.Contains(page.Worked.Stats, "3 turns") {
			t.Errorf("worked = %+v, want stored wall time and turns", page.Worked)
		}
	})

	t.Run("the raw tab filters the log by kind and text", func(t *testing.T) {
		t.Parallel()
		logPath := writeRunLog(t, `{"type":"system","subtype":"init"}`+"\n"+
			`{"type":"assistant","timestamp":"2026-08-20T12:00:01Z","message":{"content":[`+
			`{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"go vet"}}]}}`+"\n"+
			`{"type":"user","message":{"content":[`+
			`{"type":"tool_result","tool_use_id":"t1","is_error":true,"content":"vet: bad"}]}}`+"\n")
		st := detailStore(t, logPath, testNow, testNow)

		tests := []struct {
			name      string
			path      string
			summaries []string
		}{
			{name: "unfiltered", path: "/s/o/r/76?log=raw", summaries: []string{"init", "go vet", "vet: bad"}},
			{name: "by kind", path: "/s/o/r/76?log=raw&kind=assistant", summaries: []string{"go vet"}},
			{name: "by text, any case", path: "/s/o/r/76?log=raw&q=VET", summaries: []string{"go vet", "vet: bad"}},
			{name: "kind and text with no match", path: "/s/o/r/76?log=raw&kind=system&q=vet"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				page, _ := getSession(t, st, tt.path)
				var got []string
				for _, line := range page.RawLog.Lines {
					got = append(got, line.Summary)
				}
				if diff := cmp.Diff(tt.summaries, got); diff != "" {
					t.Errorf("GET %s summaries mismatch (-want +got):\n%s", tt.path, diff)
				}
				if !page.Raw || page.RawLog.Total != 3 {
					t.Errorf("GET %s raw = %t total = %d, want the raw tab over 3 lines", tt.path, page.Raw, page.RawLog.Total)
				}
			})
		}

		page, _ := getSession(t, st, "/s/o/r/76?log=raw")
		if last := page.RawLog.Lines[2]; !last.Failed || last.N != 3 {
			t.Errorf("raw line 3 = %+v, want the failed row", last)
		}
		if !strings.Contains(page.RawLog.Lines[0].JSON, `"subtype": "init"`) {
			t.Errorf("raw line 1 JSON = %q, want the line's JSON", page.RawLog.Lines[0].JSON)
		}
	})

	t.Run("shows the worktree to shell into on the branch", func(t *testing.T) {
		t.Parallel()
		page, _ := getSession(t, detailStore(t, writeLog(t, 1), testNow, testNow), "/s/o/r/76")
		if !strings.Contains(page.Row.Worktree, "/repos/repo-cc-76") || page.Row.Branch != "cc-76" {
			t.Errorf("worktree = %q branch = %q, want the worktree path", page.Row.Worktree, page.Row.Branch)
		}
	})

	t.Run("sets a finished run's answer as the final line", func(t *testing.T) {
		t.Parallel()
		logPath := writeRunLog(t, `{"type":"assistant","timestamp":"2026-08-20T12:00:00Z",`+
			`"message":{"content":[{"type":"text","text":"Shipped the rail."}]}}`+"\n"+
			`{"type":"result","subtype":"success","duration_ms":500,"num_turns":1}`+"\n")
		page, body := getSession(t, detailStore(t, logPath, testNow, testNow), "/s/o/r/76")

		if final := page.Turns[0].Log.Final; !final.IsSome() || !strings.Contains(body, "Shipped the rail.") {
			t.Errorf("final = %v, want the answer under the result head", final)
		}
	})

	t.Run("dropped log kinds never reach the page", func(t *testing.T) {
		t.Parallel()
		logPath := writeRunLog(t, mustReadTestdata(t, "dropped_kinds.jsonl"))
		_, body := getSession(t, detailStore(t, logPath, testNow, testNow), "/s/o/r/76")

		for _, dropped := range []string{"deadbeef-session", "pondering-deeply"} {
			if strings.Contains(body, dropped) {
				t.Errorf("GET /api/s/o/r/76 carries dropped kind %q", dropped)
			}
		}
		if !strings.Contains(body, "echo hi") {
			t.Errorf("GET /api/s/o/r/76 lacks %q", "echo hi")
		}
	})

	t.Run("a tool group holding a failure carries its counts", func(t *testing.T) {
		t.Parallel()
		const log = `{"type":"assistant","timestamp":"2026-01-01T00:00:00Z","message":{"content":[` +
			`{"type":"tool_use","id":"a","name":"Read","input":{"file_path":"a.go"}},` +
			`{"type":"tool_use","id":"b","name":"Read","input":{"file_path":"b.go"}}]}}` + "\n" +
			`{"type":"user","timestamp":"2026-01-01T00:00:01Z","message":{"content":[` +
			`{"type":"tool_result","tool_use_id":"a","content":"ok"},` +
			`{"type":"tool_result","tool_use_id":"b","is_error":true,"content":"no such file"}]}}` + "\n"
		page, _ := getSession(t, detailStore(t, writeRunLog(t, log), testNow, testNow), "/s/o/r/76")

		var folded []transcripts.CallGroup
		for _, phase := range page.Turns[0].Log.Phases {
			for _, item := range phase.Items {
				if item.Folded {
					folded = append(folded, item.Group)
				}
			}
		}
		if len(folded) != 1 || folded[0].Calls != 2 || folded[0].Failed != 1 {
			t.Fatalf("folded groups = %+v, want one of 2 calls with 1 failed", folded)
		}
	})

	t.Run("connects the transcript to the log stream at the end of the log", func(t *testing.T) {
		t.Parallel()
		logPath := writeLog(t, 3)
		info, err := os.Stat(logPath)
		if err != nil {
			t.Fatalf("Stat(%s): %v", logPath, err)
		}
		ticket := "https://github.com/o/r/issues/76"
		page, body := getSession(t, detailStore(t, logPath, testNow, testNow), "/s/o/r/76")

		want := fmt.Sprintf("/api/ticket/%s/log?from=%d&records=0", url.PathEscape(ticket), info.Size())
		if got := page.Turns[0].Log.StreamPath; got != want {
			t.Errorf("stream path = %q, want %q", got, want)
		}
		if !strings.Contains(body, `"arg":"step 3"`) {
			t.Errorf("GET /api/s/o/r/76 lacks the step 3 call")
		}
	})

	t.Run("an edit form has the blockers to prefill", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		reconciletest.Tickets(t, st,
			storepkg.Ticket{URL: "https://github.com/o/r/issues/1", Repo: "o/r", Branch: "cc-1-first"},
			storepkg.Ticket{
				URL: "https://github.com/o/r/issues/2", Repo: "o/r", Branch: "cc-2-second",
				BlockedBy: []string{"https://github.com/o/r/issues/1"},
			},
		)

		page, _ := getSession(t, st, "/s/o/r/2")
		if page.Row.URL != "https://github.com/o/r/issues/2" || page.Row.Branch != "cc-2-second" ||
			!slices.Equal(page.Row.BlockedBy, []string{"https://github.com/o/r/issues/1"}) {
			t.Errorf("row = %q %q %v, want the ticket, branch and blockers", page.Row.URL, page.Row.Branch, page.Row.BlockedBy)
		}
	})

	t.Run("an unknown or non-numeric ticket is 404", func(t *testing.T) {
		t.Parallel()
		server := newServer(openStore(t), testNow)
		for _, path := range []string{"/api/s/acme/web/9", "/api/s/acme/web/nine"} {
			if rec := do(t, server, http.MethodGet, path, req{}); rec.Code != http.StatusNotFound {
				t.Errorf("GET %s status = %d, want 404", path, rec.Code)
			}
		}
	})

	t.Run("the page path serves the app shell", func(t *testing.T) {
		t.Parallel()
		rec := do(t, newServer(openStore(t), testNow), http.MethodGet, "/s/acme/web/1", req{})
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body, `id="app"`) {
			t.Errorf("GET /s/acme/web/1 = %d %q, want the shell", rec.Code, rec.Body)
		}
	})

	t.Run("shows stored events, one checks grid and the worked summary", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		st, _ := sessionStore(t, sessionRunOpts{Kind: "agent"})
		started := testNow.Add(-5 * time.Minute)
		obs := derive.Observation{
			ObservedAt: testNow,
			Runs:       map[derive.TicketURL]derive.RunObservation{sessionTicket: {Alive: false}},
			PRs: map[derive.BranchRef]derive.PR{branchRef("acme/web", "cc-1"): {
				Number: 7, State: derive.Open, HeadRef: "cc-1",
				Checks: map[string]derive.CheckState{
					"unit": {
						Status: "COMPLETED", Conclusion: "SUCCESS", StartedAt: started, CompletedAt: started.Add(48 * time.Second),
					},
					"lint": {
						Status: "COMPLETED", Conclusion: "FAILURE", StartedAt: started, CompletedAt: started.Add(72 * time.Second),
						DetailsURL: "https://github.com/acme/web/actions/runs/9",
					},
				},
			}},
		}
		if err := st.SaveObservation(ctx, obs); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}
		for _, e := range []storepkg.Event{
			{Kind: "pushed", Detail: "pushed abc123 to origin/main"},
			{Kind: "checks_landed", Detail: "unit passed"},
			{Kind: "checks_landed", Detail: "lint failed"},
		} {
			e.At, e.TicketURL = testNow, sessionTicket
			if err := st.AppendEvent(ctx, e); err != nil {
				t.Fatalf("AppendEvent(%s): %v", e.Kind, err)
			}
		}

		page, body := getSession(t, st, "/s/acme/web/1")

		for _, want := range []string{"abc123 to origin/main", "1m 12s", "48s", "Worked"} {
			if !strings.Contains(body, want) {
				t.Errorf("GET /api/s/acme/web/1 lacks %q", want)
			}
		}
		grids := 0
		for _, phase := range page.Turns[0].Log.Phases {
			for _, item := range phase.Items {
				if len(item.Line.Checks) > 0 {
					grids++
				}
			}
		}
		if grids != 1 {
			t.Errorf("checks grids = %d, want per-check records folded into one grid", grids)
		}
	})

	t.Run("shows the merge line of a run whose log was pruned", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		st, _ := sessionStore(t, sessionRunOpts{Kind: "agent"})
		logPath, _, err := st.LatestRunLog(ctx, sessionTicket)
		if err != nil {
			t.Fatalf("LatestRunLog(%q): %v", sessionTicket, err)
		}
		if err := os.Remove(logPath); err != nil {
			t.Fatalf("Remove(%q): %v", logPath, err)
		}
		merged := storepkg.Event{At: testNow, TicketURL: sessionTicket, Kind: "pr_merged", Detail: "PR #1 merged"}
		if err := st.AppendEvent(ctx, merged); err != nil {
			t.Fatalf("AppendEvent(pr_merged): %v", err)
		}

		page, body := getSession(t, st, "/s/acme/web/1")
		if !strings.Contains(body, "PR #1 merged") || page.Empty {
			t.Errorf("GET /api/s/acme/web/1 empty = %t, want the merge line and no empty-log claim", page.Empty)
		}
	})

	t.Run("a running session shows a queued message until the loop consumes it", func(t *testing.T) {
		t.Parallel()
		running, _ := sessionStore(t, sessionRunOpts{Kind: "agent", Prompt: "p", KeepPrompt: true, Alive: true})
		if _, err := running.Queue(t.Context(), storepkg.VerbRequest{
			Ticket: sessionTicket, Verb: derive.VerbFollowUp, Payload: "use sqlite instead", At: testNow,
		}); err != nil {
			t.Fatalf("QueueVerbIntent(follow-up): %v", err)
		}

		page, _ := getSession(t, running, "/s/acme/web/1")
		if !slices.Equal(page.PendingMessages, []string{"use sqlite instead"}) {
			t.Errorf("pending messages = %v, want the queued one", page.PendingMessages)
		}
	})

	t.Run("a pending kill is disabled and keeps its confirmation", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStore(t, sessionRunOpts{Kind: derive.RunKindAgent, Prompt: "p", KeepPrompt: true, Alive: true})
		if _, err := st.Queue(t.Context(), storepkg.VerbRequest{
			Ticket: sessionTicket, Verb: derive.VerbKill, At: testNow,
		}); err != nil {
			t.Fatalf("QueueVerbIntent(kill): %v", err)
		}
		page, _ := getSession(t, st, "/s/acme/web/1")
		kill, ok := verbOf(page, derive.VerbKill)
		if !ok || !kill.Pending || !strings.Contains(kill.Confirm.UnwrapOr(view.Confirm{}).Body, "kill on "+sessionTicket) {
			t.Errorf("kill = %+v, want a pending verb that names its target", kill)
		}
	})

	t.Run("a merged session offers remove-worktree keyed e and its PR", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStoreEnding(t, sessionRunOpts{
			Kind: "agent", Prompt: "p", KeepPrompt: true, Outcome: derive.OutcomePush,
		})
		obs := derive.Observation{
			ObservedAt: testNow,
			Runs:       map[derive.TicketURL]derive.RunObservation{sessionTicket: {Alive: false}},
			PRs: map[derive.BranchRef]derive.PR{
				branchRef("acme/web", "cc-1"): {
					Number: 7, URL: "https://github.com/acme/web/pull/7", HeadRef: "cc-1", State: derive.Merged, MergedAt: testNow,
				},
			},
		}
		if err := st.SaveObservation(t.Context(), obs); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}

		page, _ := getSession(t, st, "/s/acme/web/1")
		if remove, ok := verbOf(page, derive.VerbRemoveWorktree); !ok || remove.Key != "e" {
			t.Errorf("remove-worktree = %+v, want it keyed e", remove)
		}
		if page.PRURL != "https://github.com/acme/web/pull/7" || page.Row.PRNumber != 7 {
			t.Errorf("PR = %q #%d, want the merged PR", page.PRURL, page.Row.PRNumber)
		}
	})

	t.Run("a ci_failed session carries a prompt of its failing checks only", func(t *testing.T) {
		t.Parallel()
		page, _ := getSession(t, ciFailedStore(t), "/s/acme/web/1")

		if !page.FixCI || !page.FollowUp {
			t.Fatalf("fix CI = %t follow-up = %t, want both", page.FixCI, page.FollowUp)
		}
		if len(page.Row.RedChecks) != 1 || page.Row.RedChecks[0].DetailsURL != failingRunURL {
			t.Errorf("red checks = %+v, want the lint run", page.Row.RedChecks)
		}
		glyphs := map[string]derive.GlyphWord{}
		for _, c := range page.Row.Checks {
			glyphs[c.Name] = c.Glyph
		}
		want := map[string]derive.GlyphWord{"unit": derive.GlyphDone, "lint": derive.GlyphFailed}
		if !maps.Equal(glyphs, want) {
			t.Errorf("check glyphs = %v, want %v", glyphs, want)
		}

		idle, _ := sessionStore(t, sessionRunOpts{Kind: "agent", Prompt: "p", KeepPrompt: true})
		if page, _ := getSession(t, idle, "/s/acme/web/1"); page.FixCI {
			t.Error("a ticket outside ci_failed offers Fix CI")
		}
	})

	t.Run("reads as one conversation across runs", func(t *testing.T) {
		t.Parallel()
		for _, tt := range []struct {
			name     string
			messages []string
		}{
			{name: "follow-ups", messages: []string{"", "also add <b>tests</b>", "ship it"}},
			{name: "one run has no you line", messages: []string{""}},
		} {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				page, _ := getSession(t, transcriptStore(t, tt.messages...), "/s/acme/web/1")

				if page.Prompt.Text != "opening prompt" {
					t.Errorf("prompt = %q, want the opening prompt", page.Prompt.Text)
				}
				var you []string
				for _, turn := range page.Turns {
					you = append(you, turn.You)
				}
				if diff := cmp.Diff(tt.messages, you); diff != "" {
					t.Errorf("turn messages mismatch (-want +got):\n%s", diff)
				}
				if len(page.Steps) != len(tt.messages) {
					t.Errorf("steps = %d, want %d", len(page.Steps), len(tt.messages))
				}
			})
		}
	})

	t.Run("the stack folds the feature's idle tickets behind counts", func(t *testing.T) {
		t.Parallel()
		page, _ := getSession(t, stackStore(t), "/s/acme/web/2")
		stack := page.Stack

		if stack.Feature != "checkout" || stack.Merged != 0 || stack.Total != 4 ||
			stack.GraphPath != "/f/checkout/graph" || stack.BoardPath != "/f/checkout/board" {
			t.Errorf("stack = %+v, want checkout 0 of 4 with its graph and board", stack)
		}
		if len(stack.InFlight) != 0 {
			t.Errorf("in flight = %+v, want nothing running", stack.InFlight)
		}
		var folds []string
		paths := map[string][]string{}
		for _, fold := range stack.Folds {
			folds = append(folds, fmt.Sprintf("%s %d", fold.Label, len(fold.Links)))
			for _, link := range fold.Links {
				paths[fold.Label] = append(paths[fold.Label], link.Path)
			}
		}
		if diff := cmp.Diff([]string{"Ready to launch 1", "Blocked 3", "Merged 0"}, folds); diff != "" {
			t.Errorf("folds mismatch (-want +got):\n%s", diff)
		}
		if diff := cmp.Diff([]string{"/s/acme/web/2", "/s/acme/web/3", "/s/acme/web/4"}, paths["Blocked"]); diff != "" {
			t.Errorf("blocked paths mismatch (-want +got):\n%s", diff)
		}
		if len(stack.Blockers) != 1 || stack.Blockers[0].Path != "/s/acme/web/1" || len(stack.Unlocks) != 2 {
			t.Errorf("blockers = %+v unlocks = %+v, want #1 blocking and #3 and #4 unlocked", stack.Blockers, stack.Unlocks)
		}
	})
}

func TestSessionInsightsTab(t *testing.T) {
	t.Parallel()
	now := testNow.Add(31*24*time.Hour + 3*time.Hour)

	figures := func(page sessionDoc) map[string]string {
		got := map[string]string{}
		for _, f := range page.Insights.Figures {
			got[f.Label] = f.Value
		}
		return got
	}

	t.Run("a calibrating merged ticket shows its figures without so-far labels", func(t *testing.T) {
		t.Parallel()
		page, _ := getSessionAt(t, insightsTicketStore(t, now, true), now, "/s/acme/alpha/7?log=insights")
		want := map[string]string{
			"Launch to merge": "2h 00m", "Agents working": "1h 00m", "Tokens": "1.5k",
			"Spend": "$4.20 (calibrating)", "Tool calls": "7", "Pushes to green": "—",
		}
		if diff := cmp.Diff(want, figures(page)); diff != "" {
			t.Errorf("figures mismatch (-want +got):\n%s", diff)
		}
		if !page.InsightsOn || !page.Insights.Spent || len(page.Insights.Runs) != 1 {
			t.Errorf("insights = %+v, want one run and spend", page.Insights)
		}
		breakdown := page.Insights.Breakdown.UnwrapOr(insights.BreakdownView{})
		got := []string{breakdown.Total, breakdown.BetweenSteps}
		for _, s := range breakdown.Stages {
			got = append(got, s.Label+" "+s.Time)
		}
		for _, s := range breakdown.Steps {
			got = append(got, s.Step+" "+s.Time)
		}
		if diff := cmp.Diff([]string{"2h 00m", "1h 00m", "Building 2h 00m", "agent 1h 00m"}, got); diff != "" {
			t.Errorf("breakdown mismatch (-want +got):\n%s", diff)
		}
		if page.Insights.ChartSrc != "/api/s/acme/alpha/7/insights/chart" {
			t.Errorf("chart src = %q, want the ticket chart route", page.Insights.ChartSrc)
		}
	})

	t.Run("a withdrawn merged ticket still opens its insights", func(t *testing.T) {
		t.Parallel()
		st := insightsTicketStore(t, now, true)
		merged := storepkg.Settlement{Outcome: storepkg.SettledMerged}
		if err := st.Withdraw(t.Context(), "https://github.com/acme/alpha/issues/7", now, merged); err != nil {
			t.Fatalf("WithdrawTicket: %v", err)
		}
		page, _ := getSessionAt(t, st, now, "/s/acme/alpha/7?log=insights")
		if got := figures(page); got["Tokens"] != "1.5k" || got["Tool calls"] != "7" {
			t.Errorf("figures = %v, want the merged ticket's tokens and tool calls", got)
		}
	})

	t.Run("a settled ticket that closed unmerged still opens", func(t *testing.T) {
		t.Parallel()
		st := insightsTicketStore(t, now, false)
		closed := storepkg.Settlement{Outcome: storepkg.SettledClosed}
		if err := st.Withdraw(t.Context(), "https://github.com/acme/alpha/issues/7", now, closed); err != nil {
			t.Fatalf("WithdrawTicket: %v", err)
		}
		rec := do(t, newServer(st, now), http.MethodGet, "/api/s/acme/alpha/7?log=insights", req{})
		if rec.Code != http.StatusOK {
			t.Errorf("GET settled closed session = %d, want 200", rec.Code)
		}
	})

	t.Run("a settled ticket carries its summary, no verbs and run logs flagged once expired", func(t *testing.T) {
		t.Parallel()
		st := insightsTicketStore(t, now, true)
		merged := storepkg.Settlement{
			Outcome: storepkg.SettledMerged, PRNumber: option.Some(12), CostUSD: 4.2,
			LaunchToMerge: option.Some(2 * time.Hour), PushesToGreen: option.Some(1),
		}
		if err := st.Withdraw(t.Context(), "https://github.com/acme/alpha/issues/7", now, merged); err != nil {
			t.Fatalf("Withdraw: %v", err)
		}
		page, _ := getSessionAt(t, st, now.Add(time.Hour), "/s/acme/alpha/7?log=insights")
		want := view.SettledSummary{
			Outcome: "Merged", PR: "#12", PRPath: "https://github.com/acme/alpha/pull/12",
			LaunchToMerge: "2h 00m", PushesToGreen: "1",
			Spend:   viewkit.Spend{Pct: "Calibrating", USD: "$4.20", Calibrating: true},
			Settled: view.Age{Stamp: now.UTC().Format(time.RFC3339)},
		}
		if diff := cmp.Diff(want, page.Settled.UnwrapOr(view.SettledSummary{})); diff != "" {
			t.Errorf("settled summary mismatch (-want +got):\n%s", diff)
		}
		if len(page.Actions) != 0 {
			t.Errorf("actions = %v, want none for a settled ticket", page.Actions)
		}
		if len(page.Insights.Runs) != 1 || page.Insights.Runs[0].LogExpired {
			t.Errorf("runs = %+v, want one run with its log kept", page.Insights.Runs)
		}

		expiry := now.Add(storepkg.RunLogRetention + time.Hour)
		if _, err := st.ClaimExpiredRunLogs(t.Context(), expiry); err != nil {
			t.Fatalf("ClaimExpiredRunLogs: %v", err)
		}
		page, _ = getSessionAt(t, st, expiry, "/s/acme/alpha/7?log=insights")
		if !page.Insights.Runs[0].LogExpired {
			t.Errorf("run log_expired = false, want true after the retention window")
		}
	})

	t.Run("an unmerged ticket labels its figures so far", func(t *testing.T) {
		t.Parallel()
		page, _ := getSessionAt(t, insightsTicketStore(t, now, false), now, "/s/acme/alpha/7?log=insights")
		got := figures(page)
		if got["Launch to merge"] != "—" || got["Tokens so far"] != "1.5k" || got["Tool calls so far"] != "7" {
			t.Errorf("figures = %v, want a dash for launch to merge and so-far labels", got)
		}
	})

	t.Run("the chart route serves the cumulative spend as JSON", func(t *testing.T) {
		t.Parallel()
		body := renderPath(t, newServer(insightsTicketStore(t, now, true), now), "/api/s/acme/alpha/7/insights/chart")
		var got insights.TicketChartWire
		if err := json.Unmarshal([]byte(body), &got); err != nil {
			t.Fatalf("GET ticket chart: decode: %v", err)
		}
		if len(got.Steps) != 1 || got.Steps[0].Tokens != 1500 || !strings.HasPrefix(got.Steps[0].At, "2026-") {
			t.Errorf("GET ticket chart steps = %+v, want one step of 1500 tokens", got.Steps)
		}
	})
}

func testVerbFromSession(t *testing.T) {
	t.Parallel()

	undoID := func(t *testing.T, rec resp) int64 {
		t.Helper()
		var got struct {
			UndoID int64 `json:"undo_id"`
		}
		if err := json.Unmarshal([]byte(rec.Body), &got); err != nil {
			t.Fatalf("POST /verb: decode %q: %v", rec.Body, err)
		}
		return got.UndoID
	}

	t.Run("a verb queues, answers its undo id and shows pending once the hold expires", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStore(t, sessionRunOpts{Kind: "agent", Prompt: "p", KeepPrompt: true, Alive: true})
		srv := newServer(st, testNow)

		rec := do(t, srv, http.MethodPost, "/api/verb", req{
			Form: url.Values{"verb": {"kill"}, "ticket": {sessionTicket}, "from": {"session"}},
		})
		if rec.Code != http.StatusOK || undoID(t, rec) == 0 {
			t.Fatalf("POST /api/verb from session = %d %q, want 200 with an undo id", rec.Code, rec.Body)
		}
		held, _ := getSession(t, st, "/s/acme/web/1")
		if kill, ok := verbOf(held, derive.VerbKill); !ok || kill.Pending {
			t.Errorf("kill inside the undo hold = %+v, want held, not pending", kill)
		}
		page, _ := getSessionAt(t, st, testNow.Add(time.Hour), "/s/acme/web/1")
		if kill, ok := verbOf(page, derive.VerbKill); !ok || !kill.Pending {
			t.Errorf("kill after the hold = %+v, want pending", kill)
		}
	})

	t.Run("undo withdraws the queued verb once and then answers 409", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStore(t, sessionRunOpts{Kind: "agent", Prompt: "p", KeepPrompt: true, Alive: true})
		srv := newServer(st, testNow)

		queued := do(t, srv, http.MethodPost, "/api/verb", req{
			Form: url.Values{"verb": {"kill"}, "ticket": {sessionTicket}, "from": {"session"}},
		})
		form := url.Values{"ticket": {sessionTicket}, "verb": {"kill"}, "intent": {fmt.Sprint(undoID(t, queued))}}

		if rec := do(t, srv, http.MethodPost, "/api/verb/undo", req{Form: form}); rec.Code != http.StatusOK {
			t.Fatalf("POST /api/verb/undo = %d %q, want 200", rec.Code, rec.Body)
		}
		if got := pendingVerbs(t, st, "kill"); len(got) != 0 {
			t.Errorf("pending kill intents after undo = %v, want none", got)
		}
		if again := do(t, srv, http.MethodPost, "/api/verb/undo", req{Form: form}); again.Code != http.StatusConflict {
			t.Errorf("second POST /verb/undo = %d, want 409", again.Code)
		}
	})

	t.Run("remove-worktree on a merged session offers no undo", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStoreEnding(t, sessionRunOpts{
			Kind: "agent", Prompt: "p", KeepPrompt: true, Outcome: derive.OutcomePush,
		})
		obs := derive.Observation{
			ObservedAt: testNow,
			Runs:       map[derive.TicketURL]derive.RunObservation{sessionTicket: {Alive: false}},
			PRs: map[derive.BranchRef]derive.PR{
				branchRef("acme/web", "cc-1"): {
					Number: 7, URL: "https://github.com/acme/web/pull/7", HeadRef: "cc-1", State: derive.Merged, MergedAt: testNow,
				},
			},
		}
		if err := st.SaveObservation(t.Context(), obs); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}

		rec := do(t, newServer(st, testNow), http.MethodPost, "/api/verb", req{
			Form: url.Values{"verb": {"remove-worktree"}, "ticket": {sessionTicket}, "from": {"session"}},
		})
		if got := undoID(t, rec); got != 0 {
			t.Errorf("POST /api/verb remove-worktree undo id = %d, want none", got)
		}
		pending, err := st.PendingIntents(t.Context(), derive.VerbRemoveWorktree)
		if err != nil {
			t.Fatalf("PendingVerbIntents(remove-worktree): %v", err)
		}
		if len(pending) != 1 || !pending[0].HoldUntil.IsZero() {
			t.Errorf("pending remove-worktree intents = %+v, want one with no hold", pending)
		}
	})

	t.Run("a follow-up queues the prompt and refuses a blank one", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStoreEnding(t, sessionRunOpts{
			Kind: "agent", Prompt: "p", KeepPrompt: true, Outcome: derive.OutcomeFailed,
		})
		srv := newServer(st, testNow)

		rec := do(t, srv, http.MethodPost, "/api/verb", req{
			Form: url.Values{
				"verb": {"follow-up"}, "ticket": {sessionTicket}, "from": {"session"}, "prompt": {"try again"},
				"model": {"opus"}, "effort": {"high"},
			},
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/verb follow-up status = %d, want 200: %s", rec.Code, rec.Body)
		}
		rec = do(t, srv, http.MethodPost, "/api/verb", req{
			Form: url.Values{"verb": {"follow-up"}, "ticket": {sessionTicket}, "from": {"session"}},
		})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("POST /api/verb blank follow-up status = %d, want 400", rec.Code)
		}
	})
}

func testPostTicketFromSession(t *testing.T) {
	t.Parallel()

	t.Run("the stack form returns to the session, which reads the applied edit", func(t *testing.T) {
		t.Parallel()
		st := stackStore(t)
		server := newServer(st, testNow)
		form := url.Values{
			"ticket":     {"https://github.com/acme/web/issues/3"},
			"branch":     {"cc-3"},
			"return":     {"/s/acme/web/3"},
			"blocked_by": {"https://github.com/acme/web/issues/1", ""},
		}

		rec := do(t, server, http.MethodPost, "/api/ticket", req{Form: form})
		if rec.Code != http.StatusSeeOther || rec.Location != "/s/acme/web/3" {
			t.Fatalf("POST /api/ticket = %d %q, want 303 /s/acme/web/3", rec.Code, rec.Location)
		}
		if err := st.EditTicket(t.Context(), "https://github.com/acme/web/issues/3", "cc-3",
			[]string{"https://github.com/acme/web/issues/1"}); err != nil {
			t.Fatalf("EditTicket(#3): %v", err)
		}
		page, _ := getSession(t, st, "/s/acme/web/3")
		var own view.StackLink
		for _, fold := range page.Stack.Folds {
			for _, link := range fold.Links {
				if link.Path == "/s/acme/web/3" {
					own = link
				}
			}
		}
		if own.Wave != 2 {
			t.Errorf("own row = %+v, want it in wave 2 after its blocker changed", own)
		}
	})

	t.Run("an off-site return goes home", func(t *testing.T) {
		t.Parallel()
		form := url.Values{
			"ticket": {"https://github.com/acme/web/issues/3"}, "branch": {"cc-3"}, "return": {"//evil.example"},
		}
		rec := do(t, newServer(stackStore(t), testNow), http.MethodPost, "/api/ticket", req{Form: form})
		if rec.Location != "/" {
			t.Errorf("POST /api/ticket return=//evil.example Location = %q, want /", rec.Location)
		}
	})
}
