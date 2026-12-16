package web_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published/publishedtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func threeGapsFixture(t *testing.T) (*storepkg.Store, string) {
	t.Helper()
	return changesFixture(t, func(repo string) string {
		var before, after strings.Builder
		for i := 1; i <= 100; i++ {
			n := strconv.Itoa(i)
			before.WriteString("l" + n + "\n")
			switch i {
			case 30:
				after.WriteString("CHANGED\n")
			case 90:
				after.WriteString("CHANGED90\n")
			case 56:
				after.WriteString("l56\nadded1\nadded2\n")
			default:
				after.WriteString("l" + n + "\n")
			}
		}
		gittest.Commit(t, repo, "big.txt", before.String())
		gittest.Run(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
		gittest.Commit(t, repo, "big.txt", after.String())
		return gittest.Run(t, repo, "rev-parse", "cc-1")
	})
}

func contextRows(oldFrom, newFrom, n int) []git.DiffLine {
	rows := make([]git.DiffLine, n)
	for i := range rows {
		rows[i] = git.DiffLine{
			Kind: git.LineContext, OldLine: oldFrom + i, NewLine: newFrom + i, Text: "l" + strconv.Itoa(oldFrom+i),
		}
	}
	return rows
}

func TestReader_Expanded(t *testing.T) {
	t.Parallel()
	st, dataDir := threeGapsFixture(t)
	spender := usage.New(cctest.Pool(st), nil)
	reposModule := repos.New(cctest.Pool(st), nil, nil, nil, nil)
	rec := reconcile.New(st, spender, config.Config{}, reconciletest.BuiltinSource())
	board := publishedtest.Board(t, rec, testNow)
	reader := view.NewReader(rec, claude.Logs{}, board, spender, nil, reposModule, dataDir, view.ReaderSettings{})
	ref := view.SessionRef{Owner: "acme", Name: "web", N: "1"}

	tests := []struct {
		name string
		e    view.Expand
		want []git.DiffLine
	}{
		{
			name: "above the first hunk takes twenty lines from the top of the file",
			e:    view.Expand{Path: "big.txt", Hunk: 0, Edge: view.ExpandAbove},
			want: contextRows(1, 1, 20),
		},
		{
			name: "below edge of the first gap takes the twenty lines next to the hunk",
			e:    view.Expand{Path: "big.txt", Hunk: 0, Edge: view.ExpandBelow},
			want: contextRows(7, 7, 20),
		},
		{
			name: "all of a gap",
			e:    view.Expand{Path: "big.txt", Hunk: 0, Edge: view.ExpandAll},
			want: contextRows(1, 1, 26),
		},
		{
			name: "a gap of exactly twenty lines closes from the top edge",
			e:    view.Expand{Path: "big.txt", Hunk: 1, Edge: view.ExpandAbove},
			want: contextRows(34, 34, 20),
		},
		{
			name: "a gap of exactly twenty lines closes from the bottom edge",
			e:    view.Expand{Path: "big.txt", Hunk: 1, Edge: view.ExpandBelow},
			want: contextRows(34, 34, 20),
		},
		{
			name: "after a hunk that adds lines the old numbers trail the new by two, from the top edge",
			e:    view.Expand{Path: "big.txt", Hunk: 2, Edge: view.ExpandAbove},
			want: contextRows(60, 62, 20),
		},
		{
			name: "after a hunk that adds lines the old numbers trail the new by two, from the bottom edge",
			e:    view.Expand{Path: "big.txt", Hunk: 2, Edge: view.ExpandBelow},
			want: contextRows(67, 69, 20),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := reader.Expanded(t.Context(), testNow, ref, tt.e)
			if err != nil {
				t.Fatalf("Expanded(%+v) error = %v", tt.e, err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Expanded(%+v) mismatch (-want +got):\n%s", tt.e, diff)
			}
		})
	}

	t.Run("repeated clicks take twenty at a time until the gap closes", func(t *testing.T) {
		t.Parallel()
		e := view.Expand{Path: "big.txt", Hunk: 0, Edge: view.ExpandAbove}
		first, err := reader.ExpandMore(t.Context(), testNow, ref, e, 0, 0)
		if err != nil || len(first.Rows) != 20 || first.Gap.Remaining != 6 {
			t.Fatalf("ExpandMore(above) = %d rows, %d left, %v, want 20 rows and 6 left",
				len(first.Rows), first.Gap.Remaining, err)
		}
		e.Edge = view.ExpandBelow
		second, err := reader.ExpandMore(t.Context(), testNow, ref, e, first.Gap.Above, first.Gap.Below)
		if err != nil {
			t.Fatalf("ExpandMore(below) error = %v", err)
		}
		if got := second.Rows[0].NewLine; got != 21 || len(second.Rows) != 6 || second.Gap.Remaining != 0 {
			t.Errorf("ExpandMore(below) = %d rows from %d, %d left, want 6 rows from 21 and none left",
				len(second.Rows), got, second.Gap.Remaining)
		}
	})

	t.Run("an unknown hunk, path or edge is no such line", func(t *testing.T) {
		t.Parallel()
		for _, e := range []view.Expand{
			{Path: "big.txt", Hunk: 9, Edge: view.ExpandAll},
			{Path: "nope.txt", Hunk: 0, Edge: view.ExpandAll},
			{Path: "big.txt", Hunk: 0, Edge: "sideways"},
		} {
			if _, err := reader.Expanded(t.Context(), testNow, ref, e); !errors.Is(err, view.ErrNoSuchLine) {
				t.Errorf("Expanded(%+v) error = %v, want ErrNoSuchLine", e, err)
			}
		}
	})
}

func TestChangesPage_expand(t *testing.T) {
	t.Parallel()

	t.Run("each file reports its hidden lines and a twenty-line step leaves the rest", func(t *testing.T) {
		t.Parallel()
		st, dataDir := threeGapsFixture(t)
		server := openServer(st, fixedClock(testNow), dataDir)

		page := decode[struct {
			Files []struct {
				Gaps []struct {
					Remaining int `json:"remaining"`
				} `json:"gaps"`
			} `json:"files"`
		}](t, do(t, server, http.MethodGet, changesAPI, req{}))
		var big []int
		for _, f := range page.Files {
			if len(f.Gaps) == 3 {
				for _, g := range f.Gaps {
					big = append(big, g.Remaining)
				}
			}
		}
		if len(big) != 3 || big[0] != 26 {
			t.Fatalf("GET %s gaps = %v, want 3 with the first 26 hidden lines", changesAPI, big)
		}

		target := changesAPI + "/expand?path=big.txt&hunk=0&edge=above&above=0&below=0"
		rec := do(t, server, http.MethodGet, target, req{})
		got := decode[struct {
			Rows []json.RawMessage `json:"rows"`
			Gap  struct {
				Remaining    int  `json:"remaining"`
				CanExpandAll bool `json:"can_expand_all"`
			} `json:"gap"`
		}](t, rec)
		if rec.Code != http.StatusOK || len(got.Rows) != 20 || got.Gap.Remaining != 6 || !got.Gap.CanExpandAll {
			t.Errorf("GET %s = %d, %d rows, %+v, want 20 rows with 6 left and Expand all",
				target, rec.Code, len(got.Rows), got.Gap)
		}
	})
}
