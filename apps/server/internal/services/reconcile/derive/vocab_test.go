package derive_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestParseVerb(t *testing.T) {
	t.Parallel()

	for _, in := range []string{"bogus", ""} {
		t.Run("rejects "+in, func(t *testing.T) {
			t.Parallel()
			if _, err := derive.ParseVerb(in); err == nil {
				t.Errorf("ParseVerb(%q) error = nil, want one", in)
			}
		})
	}
}

func TestParseRunKind(t *testing.T) {
	t.Parallel()

	if _, err := derive.ParseRunKind("review"); err == nil {
		t.Error(`ParseRunKind("review") error = nil, want one`)
	}
}

func TestParseRepoPhase(t *testing.T) {
	t.Parallel()

	if _, err := derive.ParseRepoPhase("gone"); err == nil {
		t.Error(`ParseRepoPhase("gone") error = nil, want one`)
	}
}

func TestParseRefusalKind(t *testing.T) {
	t.Parallel()

	if _, err := derive.ParseRefusalKind("merge"); err == nil {
		t.Error(`ParseRefusalKind("merge") error = nil, want one`)
	}
}

func TestVerb_IsRowVerb(t *testing.T) {
	t.Parallel()

	for verb, want := range map[derive.Verb]bool{
		derive.VerbKill: true, derive.VerbReRun: true, derive.VerbRetryPush: true, derive.VerbRemoveWorktree: true,
		derive.VerbCancel: true, derive.VerbRefresh: true, derive.VerbAbort: true, derive.VerbFollowUp: true,
		derive.VerbLaunch: false, derive.VerbImport: false, derive.VerbTrack: false, derive.VerbUnknown: false,
	} {
		t.Run(string(verb), func(t *testing.T) {
			t.Parallel()
			if got := verb.IsRowVerb(); got != want {
				t.Errorf("%q.IsRowVerb() = %t, want %t", verb, got, want)
			}
		})
	}
}

func TestRunKind_Predicates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind                                             derive.RunKind
		steerable, startsSession, takesSystem, isCommand bool
	}{
		{kind: derive.RunKindAgent, steerable: true, startsSession: true, takesSystem: true},
		{kind: derive.RunKindFollowUp, steerable: true, startsSession: true},
		{kind: derive.RunKindResolve, startsSession: true, takesSystem: true},
		{kind: derive.RunKindCommand, isCommand: true},
		{kind: derive.RunKindVerify, isCommand: true},
		{kind: derive.RunKindUnknown},
	}
	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			t.Parallel()
			if got := tt.kind.Steerable(); got != tt.steerable {
				t.Errorf("%q.Steerable() = %v, want %v", tt.kind, got, tt.steerable)
			}
			if got := tt.kind.StartsSession(); got != tt.startsSession {
				t.Errorf("%q.StartsSession() = %v, want %v", tt.kind, got, tt.startsSession)
			}
			if got := tt.kind.TakesSystemPrompt(); got != tt.takesSystem {
				t.Errorf("%q.TakesSystemPrompt() = %v, want %v", tt.kind, got, tt.takesSystem)
			}
			if got := tt.kind.IsCommand(); got != tt.isCommand {
				t.Errorf("%q.IsCommand() = %v, want %v", tt.kind, got, tt.isCommand)
			}
		})
	}
}
