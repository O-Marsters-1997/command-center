package agentlog_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

func TestParseMetrics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		fixture string
		want    agentlog.RunMetrics
	}{
		{
			name:    "a settled run reads cost off the result line",
			fixture: "run27.jsonl",
			want: agentlog.RunMetrics{
				Wall:  option.Some(561464 * time.Millisecond),
				Turns: 4, Input: 82, CacheWrite: 62232, CacheRead: 9858576, Output: 35983,
				Tools:  map[string]int{"Bash": 2, "Read": 1, "Skill": 2},
				Skills: []string{"go-idiomatic", "clean-comments"},
				Phases: []agentlog.PhaseTokens{{Tokens: 28716}, {Skill: "go-idiomatic", Tokens: 2814}},
				Requests: []agentlog.RequestUsage{
					{Input: 2, CacheCreate: 28560, CacheCreate1h: 28560, CacheRead: 24902, Output: 6},
					{Input: 2, CacheCreate: 138, CacheCreate1h: 138, CacheRead: 125101, Output: 8},
					{Input: 2, CacheCreate: 241, CacheCreate1h: 241, CacheRead: 176056, Output: 3},
					{Input: 2, CacheCreate: 2562, CacheCreate1h: 2562, CacheRead: 253508, Output: 4},
				},
			},
		},
		{
			name:    "a run with no result line keeps its requests and has no cost",
			fixture: "alive.jsonl",
			want: agentlog.RunMetrics{
				Turns: 3, Input: 11, CacheWrite: 22, CacheRead: 33, Output: 16,
				Tools:  map[string]int{"Bash": 1, "Edit": 1, "Skill": 1},
				Skills: []string{"tdd"},
				Phases: []agentlog.PhaseTokens{{Tokens: 42}, {Skill: "tdd", Tokens: 7}},
				Requests: []agentlog.RequestUsage{
					{Input: 10, CacheCreate: 20, CacheRead: 30, Output: 5},
					{Input: 1, CacheCreate: 2, CacheRead: 3, Output: 4},
					{Output: 7},
				},
			},
		},
		{
			name:    "tasks stopped when the process exits are still in flight at turn end",
			fixture: "run34.jsonl",
			want: agentlog.RunMetrics{
				Wall:     option.Some(6187 * time.Millisecond),
				InFlight: []string{"implementation subagent", "background command"},
			},
		},
		{
			name:    "a dialect that emits no cost has no CostUSD, not zero",
			fixture: "no_cost.jsonl",
			want: agentlog.RunMetrics{
				Wall: option.Some(500 * time.Millisecond), Turns: 1, Input: 5, Output: 3, Tools: map[string]int{"Bash": 1},
				Phases:   []agentlog.PhaseTokens{{Tokens: 3}},
				Requests: []agentlog.RequestUsage{{Output: 3}},
			},
		},
		{
			name:    "subagent requests are not turns but their tools are counted",
			fixture: "subagent.jsonl",
			want: agentlog.RunMetrics{
				Turns: 2, Input: 4, Output: 4, Tools: map[string]int{"Task": 1, "Bash": 1},
				Phases:   []agentlog.PhaseTokens{{Tokens: 8}},
				Requests: slices.Repeat([]agentlog.RequestUsage{{Input: 1, Output: 1}}, 4),
			},
		},
		{
			name:    "requests are attributed to the latest skill of their own agent, else the main agent's",
			fixture: "skills.jsonl",
			want: agentlog.RunMetrics{
				Turns: 3, Input: 15, CacheWrite: 10, CacheRead: 500, Output: 15,
				Tools:  map[string]int{"Skill": 2, "Task": 1},
				Skills: []string{"tdd", "code-review"},
				Phases: []agentlog.PhaseTokens{
					{Skill: "", Tokens: 12},
					{Skill: "tdd", Tokens: 20},
					{Skill: "code-review", Tokens: 8},
				},
				Requests: []agentlog.RequestUsage{
					{Input: 1, CacheCreate: 10, CacheRead: 100, Output: 1},
					{Input: 2, CacheRead: 100, Output: 2},
					{Input: 3, CacheRead: 100, Output: 3},
					{Input: 4, CacheRead: 100, Output: 4},
					{Input: 5, CacheRead: 100, Output: 5},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := agentlog.ParseMetrics(filepath.Join("testdata", tt.fixture))
			if err != nil {
				t.Fatalf("ParseMetrics(%s) error = %v", tt.fixture, err)
			}
			equalOption := cmpopts.EquateComparable(option.Option[float64]{}, option.Option[time.Duration]{})
			tokensOnly := cmpopts.IgnoreFields(agentlog.RequestUsage{}, "At", "Model")
			weightless := cmpopts.IgnoreFields(agentlog.PhaseTokens{}, "WeightUSD")
			unweighed := cmpopts.IgnoreFields(agentlog.RunMetrics{}, "Weight")
			if diff := cmp.Diff(tt.want, got, equalOption, tokensOnly, weightless, unweighed); diff != "" {
				t.Errorf("ParseMetrics(%s) mismatch (-want +got):\n%s", tt.fixture, diff)
			}
		})
	}

	t.Run("errors", func(t *testing.T) {
		t.Parallel()
		empty := filepath.Join(t.TempDir(), "empty.jsonl")
		if err := os.WriteFile(empty, nil, 0o600); err != nil {
			t.Fatalf("write empty log: %v", err)
		}
		tests := []struct {
			name string
			path string
		}{
			{name: "an absent log", path: filepath.Join(t.TempDir(), "missing.jsonl")},
			{name: "an empty log", path: empty},
			{name: "a log truncated before its first complete line", path: filepath.Join("testdata", "corrupt.jsonl")},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				if _, err := agentlog.ParseMetrics(tt.path); err == nil {
					t.Errorf("ParseMetrics(%s) error = nil, want one", tt.name)
				}
			})
		}
	})
}
