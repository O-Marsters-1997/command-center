package transcripts_test

import (
	"fmt"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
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
		kind harness.Kind
		want bool
	}{
		{mode: transcripts.LogAll, kind: harness.EventTool, want: true},
		{mode: transcripts.LogAll, kind: harness.EventFail, want: true},
		{mode: transcripts.LogSkills, kind: harness.EventSkill, want: true},
		{mode: transcripts.LogSkills, kind: harness.EventTool},
		{mode: transcripts.LogSkills, kind: harness.EventFail},
		{mode: transcripts.LogTools, kind: harness.EventTool, want: true},
		{mode: transcripts.LogTools, kind: harness.EventFile, want: true},
		{mode: transcripts.LogTools, kind: harness.EventFail},
		{mode: transcripts.LogFails, kind: harness.EventFail, want: true},
		{mode: transcripts.LogFails, kind: harness.EventPass},
		{mode: transcripts.LogAll, kind: harness.EventCommit, want: true},
		{mode: transcripts.LogTools, kind: harness.EventCommit, want: true},
		{mode: transcripts.LogSkills, kind: harness.EventCommit},
		{mode: transcripts.LogFails, kind: harness.EventCommit},
		{mode: transcripts.LogAll, kind: harness.EventSay, want: true},
		{mode: transcripts.LogTools, kind: harness.EventSay},
		{mode: transcripts.LogFails, kind: harness.EventSay},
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

	passed := harness.Event{Kind: harness.EventCmd, Done: true}
	failed := harness.Event{Kind: harness.EventCmd, Done: true, ExitCode: 1}
	running := harness.Event{Kind: harness.EventCmd}
	tests := []struct {
		name  string
		mode  transcripts.LogFilter
		event harness.Event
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
