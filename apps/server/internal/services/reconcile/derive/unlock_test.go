package derive_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestUnlocked(t *testing.T) {
	t.Parallel()

	root := derive.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1-first"}
	dependent := derive.Ticket{
		URL:       "sandbox://CC-2",
		Repo:      "cc-sandbox",
		Branch:    "cc-2-second",
		BlockedBy: []derive.TicketURL{"sandbox://CC-1"},
	}
	secondBlocker := derive.Ticket{URL: "sandbox://CC-3", Repo: "cc-sandbox", Branch: "cc-3-third"}
	fanIn := derive.Ticket{
		URL:       "sandbox://CC-4",
		Repo:      "cc-sandbox",
		Branch:    "cc-4-fourth",
		BlockedBy: []derive.TicketURL{"sandbox://CC-1", "sandbox://CC-3"},
	}
	crossRepoBlocker := derive.Ticket{URL: "sandbox://PLA-9", Repo: "other-repo", Branch: "pla-9"}
	withCrossRepoEdge := derive.Ticket{
		URL:       "sandbox://CC-5",
		Repo:      "cc-sandbox",
		Branch:    "cc-5-fifth",
		BlockedBy: []derive.TicketURL{"sandbox://CC-1", "sandbox://PLA-9"},
	}
	byURL := map[derive.TicketURL]derive.Ticket{
		root.URL:              root,
		dependent.URL:         dependent,
		secondBlocker.URL:     secondBlocker,
		fanIn.URL:             fanIn,
		crossRepoBlocker.URL:  crossRepoBlocker,
		withCrossRepoEdge.URL: withCrossRepoEdge,
	}

	unlocked := []struct {
		name     string
		ticket   derive.Ticket
		prs      map[string]derive.PRState
		stacking bool
		wantBase string

		wantMerged bool
	}{
		{
			name:     "no blockers unlocks off main",
			ticket:   root,
			prs:      map[string]derive.PRState{},
			wantBase: "main",
		},
		{
			name:     "a blocker with an open pull request unlocks off main while stacking is off",
			ticket:   dependent,
			prs:      map[string]derive.PRState{"cc-1-first": derive.Open},
			stacking: false,
			wantBase: "main",
		},
		{
			name:     "a blocker with an open pull request unlocks off the blocker's branch while stacking is on",
			ticket:   dependent,
			prs:      map[string]derive.PRState{"cc-1-first": derive.Open},
			stacking: true,
			wantBase: "cc-1-first",
		},
		{
			name:     "a merged blocker unlocks off main while stacking is off",
			ticket:   dependent,
			prs:      map[string]derive.PRState{"cc-1-first": derive.Merged},
			stacking: false,
			wantBase: "main", wantMerged: true,
		},
		{
			name:     "a merged blocker unlocks off main even while stacking is on",
			ticket:   dependent,
			prs:      map[string]derive.PRState{"cc-1-first": derive.Merged},
			stacking: true,
			wantBase: "main", wantMerged: true,
		},
		{
			name:     "two blockers both merged unlocks off main",
			ticket:   fanIn,
			prs:      map[string]derive.PRState{"cc-1-first": derive.Merged, "cc-3-third": derive.Merged},
			wantBase: "main", wantMerged: true,
		},
		{
			name:   "a cross-repo blocker changes neither unlock nor base",
			ticket: withCrossRepoEdge,
			prs: map[string]derive.PRState{
				"cc-1-first": derive.Open,
			},
			stacking: true,
			wantBase: "cc-1-first",
		},
	}

	for _, tt := range unlocked {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := derive.Unlocked(tt.ticket, byURL, tt.prs, tt.stacking)
			if !got.Unlocked || got.BaseBranch != tt.wantBase {
				t.Errorf("Unlocked(%s, %v, stacking %t) = %+v, want unlocked off %q",
					tt.ticket.URL, tt.prs, tt.stacking, got, tt.wantBase)
			}
			if got.BlockersMerged != tt.wantMerged {
				t.Errorf("Unlocked(%s, %v).BlockersMerged = %t, want %t",
					tt.ticket.URL, tt.prs, got.BlockersMerged, tt.wantMerged)
			}
			if got.Reason == "" {
				t.Errorf("Unlocked(%s, %v).Reason = \"\", want one", tt.ticket.URL, tt.prs)
			}
			if len(got.Blocking) != 0 {
				t.Errorf("Unlocked(%s, %v).Blocking = %v, want none", tt.ticket.URL, tt.prs, got.Blocking)
			}
		})
	}

	blocked := []struct {
		name         string
		ticket       derive.Ticket
		prs          map[string]derive.PRState
		wantBlocking []derive.TicketURL
		reasonNames  string
	}{
		{"a blocker with no pull request stays blocked", dependent, map[string]derive.PRState{},
			[]derive.TicketURL{"sandbox://CC-1"}, "sandbox://CC-1"},
		{"a blocker whose pull request is closed unmerged stays blocked", dependent,
			map[string]derive.PRState{"cc-1-first": derive.Closed}, []derive.TicketURL{"sandbox://CC-1"}, "sandbox://CC-1"},
		{"two blockers with one merely open stays blocked", fanIn,
			map[string]derive.PRState{"cc-1-first": derive.Open, "cc-3-third": derive.Merged},
			[]derive.TicketURL{"sandbox://CC-1"}, "sandbox://CC-1"},
	}
	for _, tt := range blocked {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := derive.Unlocked(tt.ticket, byURL, tt.prs, false)
			if got.Unlocked || got.BaseBranch != "" {
				t.Errorf("Unlocked(%s, %v) = %+v, want blocked without a base", tt.ticket.URL, tt.prs, got)
			}
			if !strings.Contains(string(got.Reason), tt.reasonNames) {
				t.Errorf("Unlocked(%s, %v).Reason = %q, want it to name %q", tt.ticket.URL, tt.prs, got.Reason, tt.reasonNames)
			}
			sorted := cmpopts.SortSlices(func(a, b derive.TicketURL) bool { return a < b })
			if diff := cmp.Diff(tt.wantBlocking, got.Blocking, sorted); diff != "" {
				t.Errorf("Unlocked(%s, %v).Blocking mismatch (-want +got):\n%s", tt.ticket.URL, tt.prs, diff)
			}
		})
	}

	t.Run("blocker closed flag", unlockedBlockerClosed)
	t.Run("an unknown blocker stays blocked", unlockedUnknownBlocker)
}

func unlockedBlockerClosed(t *testing.T) {
	t.Parallel()

	root := derive.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1-first"}
	dependent := derive.Ticket{
		URL: "sandbox://CC-2", Repo: "cc-sandbox", Branch: "cc-2-second",
		BlockedBy: []derive.TicketURL{"sandbox://CC-1"},
	}
	byURL := map[derive.TicketURL]derive.Ticket{root.URL: root, dependent.URL: dependent}

	tests := []struct {
		name string
		prs  map[string]derive.PRState
		want bool
	}{
		{name: "no pull request at all", prs: map[string]derive.PRState{}, want: false},
		{name: "closed without merging",
			prs: map[string]derive.PRState{"cc-1-first": derive.Closed}, want: true},
		{name: "open", prs: map[string]derive.PRState{"cc-1-first": derive.Open}, want: false},
		{name: "merged", prs: map[string]derive.PRState{"cc-1-first": derive.Merged}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := derive.Unlocked(dependent, byURL, tt.prs, false).BlockerClosed
			if got != tt.want {
				t.Errorf("Unlocked(%s, %v).BlockerClosed = %t, want %t", dependent.URL, tt.prs, got, tt.want)
			}
		})
	}
}

func unlockedUnknownBlocker(t *testing.T) {
	t.Parallel()

	ticket := derive.Ticket{URL: "sandbox://CC-9", BlockedBy: []derive.TicketURL{"sandbox://GHOST"}}
	got := derive.Unlocked(ticket, map[derive.TicketURL]derive.Ticket{}, map[string]derive.PRState{}, false)
	if got.Unlocked || !strings.Contains(string(got.Reason), "sandbox://GHOST") {
		t.Errorf("Unlocked(%s, no tickets) = %+v, want blocked naming sandbox://GHOST", ticket.URL, got)
	}
}
