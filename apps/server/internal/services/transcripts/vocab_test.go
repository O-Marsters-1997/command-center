package transcripts_test

import (
	"fmt"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
)

func TestRecordShown(t *testing.T) {
	t.Parallel()
	if transcripts.RecordShown(reconcile.Event{Kind: "stage_entered"}) {
		t.Error("RecordShown(stage_entered) = true, want false")
	}
	if !transcripts.RecordShown(reconcile.Event{Kind: reconcile.EventStateEntered}) {
		t.Error("RecordShown(state_entered) = false, want true")
	}
	if !transcripts.RecordShown(reconcile.Event{Kind: reconcile.EventPROpened}) {
		t.Error("RecordShown(pr_opened) = false, want true")
	}
}

func TestKindShown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		mode transcripts.LogFilter
		kind agentlog.Kind
		want bool
	}{
		{mode: transcripts.LogAll, kind: agentlog.Tool, want: true},
		{mode: transcripts.LogAll, kind: agentlog.Fail, want: true},
		{mode: transcripts.LogSkills, kind: agentlog.Skill, want: true},
		{mode: transcripts.LogSkills, kind: agentlog.Tool},
		{mode: transcripts.LogSkills, kind: agentlog.Fail},
		{mode: transcripts.LogTools, kind: agentlog.Tool, want: true},
		{mode: transcripts.LogTools, kind: agentlog.File, want: true},
		{mode: transcripts.LogTools, kind: agentlog.Fail},
		{mode: transcripts.LogFails, kind: agentlog.Fail, want: true},
		{mode: transcripts.LogFails, kind: agentlog.Pass},
		{mode: transcripts.LogAll, kind: agentlog.Commit, want: true},
		{mode: transcripts.LogTools, kind: agentlog.Commit, want: true},
		{mode: transcripts.LogSkills, kind: agentlog.Commit},
		{mode: transcripts.LogFails, kind: agentlog.Commit},
		{mode: transcripts.LogAll, kind: agentlog.Say, want: true},
		{mode: transcripts.LogTools, kind: agentlog.Say},
		{mode: transcripts.LogFails, kind: agentlog.Say},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s %s", tt.mode, tt.kind), func(t *testing.T) {
			t.Parallel()
			if got := transcripts.KindShown(tt.mode, tt.kind); got != tt.want {
				t.Errorf("KindShown(%q, %v) = %v, want %v", tt.mode, tt.kind, got, tt.want)
			}
		})
	}
}

func TestEventShown(t *testing.T) {
	t.Parallel()

	passed := agentlog.Event{Kind: agentlog.Cmd, Done: true}
	failed := agentlog.Event{Kind: agentlog.Cmd, Done: true, ExitCode: 1}
	running := agentlog.Event{Kind: agentlog.Cmd}
	tests := []struct {
		name  string
		mode  transcripts.LogFilter
		event agentlog.Event
		want  bool
	}{
		{name: "all passed", mode: transcripts.LogAll, event: passed, want: true},
		{name: "tools passed", mode: transcripts.LogTools, event: passed, want: true},
		{name: "tools running", mode: transcripts.LogTools, event: running, want: true},
		{name: "skills failed", mode: transcripts.LogSkills, event: failed},
		{name: "fails passed", mode: transcripts.LogFails, event: passed},
		{name: "fails running", mode: transcripts.LogFails, event: running},
		{name: "fails failed", mode: transcripts.LogFails, event: failed, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := transcripts.EventShown(tt.mode, tt.event); got != tt.want {
				t.Errorf("EventShown(%q, %+v) = %v, want %v", tt.mode, tt.event, got, tt.want)
			}
		})
	}
}
