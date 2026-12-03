package memory_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	memory "github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/derive"
)

func TestBreakdownOf(t *testing.T) {
	t.Parallel()
	procs := []memory.ProcFact{
		{RunID: 1, Pid: 10, Name: "go", RSS: 2},
		{RunID: 2, Pid: 20, Name: "claude", RSS: 5},
		{RunID: 1, Pid: 11, Name: "claude", RSS: 4},
	}
	tests := []struct {
		name  string
		used  int64
		procs []memory.ProcFact
		want  memory.Breakdown
	}{
		{"heaviest run and process first", 20, procs, memory.Breakdown{
			Runs: []memory.RunShare{
				{RunID: 1, RSS: 6, Procs: []memory.ProcFact{procs[2], procs[0]}},
				{RunID: 2, RSS: 5, Procs: []memory.ProcFact{procs[1]}},
			},
			Other: 9,
		}},
		{"other floors at zero", 8, procs[1:2], memory.Breakdown{
			Runs: []memory.RunShare{{RunID: 2, RSS: 5, Procs: []memory.ProcFact{procs[1]}}}, Other: 3,
		}},
		{"over-counted rss", 4, procs[1:2], memory.Breakdown{
			Runs: []memory.RunShare{{RunID: 2, RSS: 5, Procs: []memory.ProcFact{procs[1]}}},
		}},
		{"no processes", 7, nil, memory.Breakdown{Runs: []memory.RunShare{}, Other: 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := memory.BreakdownOf(memory.BucketPeak{Used: tt.used}, tt.procs)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("BreakdownOf mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRunPeak_Heavy(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		peak memory.RunPeak
		want bool
	}{
		{"below ninety percent", memory.RunPeak{RSS: 89, Total: 100}, false},
		{"exactly ninety percent", memory.RunPeak{RSS: 90, Total: 100}, true},
		{"unknown total", memory.RunPeak{RSS: 90}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.peak.Heavy(); got != tt.want {
				t.Errorf("Heavy() = %v, want %v", got, tt.want)
			}
		})
	}
}
