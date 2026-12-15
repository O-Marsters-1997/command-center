package view

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/settings"
)

func TestSettingsPageGroupsRowsAndOmitsEmptySections(t *testing.T) {
	secs := []settings.Section{
		{ID: "a", Label: "A", NavGroup: "G"},
		{ID: "b", Label: "B", NavGroup: "G"},
		{ID: "empty", Label: "Empty", NavGroup: "H"},
	}
	defs := []settings.Def{
		{Key: "k1", Section: "a", Group: "One", Label: "L1", Control: settings.ControlReadonly},
		{Key: "k2", Section: "a", Group: "One", Label: "L2", Control: settings.ControlReadonly},
		{Key: "new.key", Section: "b", Group: "Two", Label: "New", Control: settings.ControlReadonly},
	}
	page := buildSettingsPage(secs, defs, map[settings.Key]string{"new.key": "v"}, nil)

	if len(page.Nav) != 1 || len(page.Nav[0].Sections) != 2 {
		t.Fatalf("nav = %+v, want one group of two sections", page.Nav)
	}
	if rows := page.Nav[0].Sections[0].Groups[0].Rows; len(rows) != 2 {
		t.Errorf("section a rows = %d, want 2", len(rows))
	}
	got := page.Nav[0].Sections[1].Groups[0].Rows[0]
	if got.Key != "new.key" || got.Text != "v" {
		t.Errorf("new row = %+v, want key new.key text v", got)
	}
}

func TestSettingsPageRealRegistry(t *testing.T) {
	page := NewSettingsPage(map[settings.Key]string{settings.AgentCommand: "claude -p", settings.GitHubLogin: "me"}, nil)
	var n int
	for _, g := range page.Nav {
		for _, s := range g.Sections {
			for _, gr := range s.Groups {
				n += len(gr.Rows)
			}
		}
	}
	if n != len(settings.Registry) {
		t.Errorf("rows = %d, want %d", n, len(settings.Registry))
	}
}
