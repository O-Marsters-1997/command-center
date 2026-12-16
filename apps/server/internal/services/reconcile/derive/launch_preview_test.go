package derive_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestPreview(t *testing.T) {
	t.Parallel()

	open := func(url derive.TicketURL) derive.LaunchCandidate {
		return derive.LaunchCandidate{URL: url, Unlock: noBlockers, Authorised: true, PromptHashMatches: true}
	}
	blocked := func(url, blocker derive.TicketURL) derive.LaunchCandidate {
		c := open(url)
		c.Unlock = derive.Unlock{Reason: "blocked", Blocking: []derive.TicketURL{blocker}}
		return c
	}
	ran := open("sandbox://CC-4")
	ran.HasRun = true
	conflicted := open("sandbox://CC-5")
	conflicted.ConflictedBase = "cc-9"

	candidates := []derive.LaunchCandidate{
		open("sandbox://CC-1"), open("sandbox://CC-2"), blocked("sandbox://CC-3", "sandbox://CC-1"), ran, conflicted,
	}
	picks := []derive.TicketURL{
		"sandbox://CC-1", "sandbox://CC-2", "sandbox://CC-3", "sandbox://CC-4", "sandbox://CC-5", "sandbox://CC-404",
	}

	tests := []struct {
		name   string
		caps   derive.Caps
		paused bool
		want   []derive.PreviewOutcome
	}{
		{
			name: "plenty of slots launches the unlocked, arms the blocked and refuses the ineligible",
			caps: derive.Caps{Agents: 5},
			want: []derive.PreviewOutcome{
				derive.PreviewLaunch, derive.PreviewLaunch, derive.PreviewArm,
				derive.PreviewRefuse, derive.PreviewRefuse, derive.PreviewRefuse,
			},
		},
		{
			name: "a full agent cap arms what does not fit",
			caps: derive.Caps{Agents: 1},
			want: []derive.PreviewOutcome{
				derive.PreviewLaunch, derive.PreviewArm, derive.PreviewArm,
				derive.PreviewRefuse, derive.PreviewRefuse, derive.PreviewRefuse,
			},
		},
		{
			name:   "paused never launches",
			caps:   derive.Caps{Agents: 5},
			paused: true,
			want: []derive.PreviewOutcome{
				derive.PreviewArm, derive.PreviewArm, derive.PreviewArm,
				derive.PreviewRefuse, derive.PreviewRefuse, derive.PreviewRefuse,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := derive.Preview(picks, candidates, derive.Load{}, tt.caps, tt.paused)

			var outcomes []derive.PreviewOutcome
			var launched []derive.TicketURL
			for _, p := range got.Picks {
				outcomes = append(outcomes, p.Outcome)
				if p.Outcome == derive.PreviewLaunch {
					launched = append(launched, p.URL)
				}
				if p.Outcome == derive.PreviewRefuse && p.Refusal == "" {
					t.Errorf("Preview pick %s refused without a reason", p.URL)
				}
			}
			if diff := cmp.Diff(tt.want, outcomes); diff != "" {
				t.Errorf("Preview outcomes mismatch (-want +got):\n%s", diff)
			}
			plan := derive.LaunchPlan(candidates, derive.Load{}, tt.caps, tt.paused)
			notPicked := func(u derive.TicketURL) bool { return !slices.Contains(picks, u) }
			if want := slices.DeleteFunc(slices.Clone(plan), notPicked); !slices.Equal(want, launched) {
				t.Errorf("Preview launches %v, LaunchPlan launches %v", launched, want)
			}
		})
	}

	t.Run("an armed pick is listed under the blocker whose merge launches it", func(t *testing.T) {
		t.Parallel()
		got := derive.Preview(picks, candidates, derive.Load{}, derive.Caps{Agents: 5}, false)
		want := []derive.PreviewStep{{When: "sandbox://CC-1", Launches: []derive.TicketURL{"sandbox://CC-3"}}}
		if diff := cmp.Diff(want, got.Then); diff != "" {
			t.Errorf("Preview Then mismatch (-want +got):\n%s", diff)
		}
		if want := (derive.Load{Agents: 2}); got.SlotsUsed != want {
			t.Errorf("Preview SlotsUsed = %+v, want %+v", got.SlotsUsed, want)
		}
	})
}
