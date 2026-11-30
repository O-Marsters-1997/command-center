package web_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	storepkg "github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/web/htmltest"
)

func testLayoutScopeMenu(t *testing.T) {
	t.Parallel()

	t.Run("lists projects then loose repos with keys", func(t *testing.T) {
		t.Parallel()
		st := track(t, openStore(t), alphaRepo, betaRepo, soloRepo)
		if err := st.CreateProject(t.Context(), storepkg.NewProject{
			Name: "acme", Hue: 1, Repos: []string{"acme/alpha", "acme/beta"}, At: testNow,
		}); err != nil {
			t.Fatalf("CreateProject(acme): %v", err)
		}

		page := renderPath(t, openServer(st, fixedClock(testNow), ""), "/repos/acme/alpha")
		menu := htmltest.Parse(t, page).One(t, "[data-scope-menu]")
		if got := menu.One(t, "summary").Text(); !strings.Contains(got, "acme") {
			t.Errorf("GET /repos/acme/alpha scope summary = %q, want acme", got)
		}
		var got []string
		for _, link := range menu.Find("nav a") {
			a := attrs(link, "href", "data-key")
			got = append(got, a["href"]+" "+a["data-key"])
		}
		want := []string{"/tickets g 0", "/tickets?project=acme g 1", "/tickets?repo=acme%2Fsolo g 2"}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("GET /tickets scope links mismatch (-want +got):\n%s", diff)
		}
	})
}
