package view

import (
	"strconv"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/settings"
)

type SettingsPage struct {
	Copy SettingsCopy       `json:"copy"`
	Nav  []SettingsNavGroup `json:"nav"`
}

type SettingsCopy struct {
	Title       string    `json:"title"`
	Back        string    `json:"back"`
	Search      string    `json:"search"`
	SearchCrumb string    `json:"search_crumb"`
	Result      [2]string `json:"result"`
	EmptyTitle  string    `json:"empty_title"`
	EmptyHint   string    `json:"empty_hint"`
	Clear       string    `json:"clear"`
	Undo        string    `json:"undo"`
	Undone      string    `json:"undone"`
	Gives       string    `json:"gives"`
	Reset       string    `json:"reset"`
}

type SettingsNavGroup struct {
	Group    string            `json:"group"`
	Sections []SettingsSection `json:"sections"`
}

type SettingsSection struct {
	ID     settings.SectionID `json:"id"`
	Label  string             `json:"label"`
	Icon   string             `json:"icon"`
	Groups []SettingsGroup    `json:"groups"`
}

type SettingsGroup struct {
	Title string       `json:"title"`
	Rows  []SettingRow `json:"rows"`
}

type SettingRow struct {
	Key      settings.Key        `json:"key"`
	Control  settings.Control    `json:"control"`
	Source   settings.Source     `json:"source"`
	Label    string              `json:"label"`
	Help     string              `json:"help"`
	Text     string              `json:"text"`
	Number   option.Option[int]  `json:"number"`
	On       option.Option[bool] `json:"on"`
	Pct      option.Option[int]  `json:"pct"`
	Slider   bool                `json:"slider"`
	Min      int                 `json:"min"`
	Max      int                 `json:"max"`
	Unit     string              `json:"unit"`
	Off      string              `json:"off"`
	Options  []string            `json:"options"`
	Mono     bool                `json:"mono"`
	Default  string              `json:"default"`
	CanReset bool                `json:"can_reset"`
	Keywords []string            `json:"keywords"`
}

type SettingWrite struct {
	Key   settings.Key `form:"key" json:"key"`
	Value string       `form:"value" json:"value"`
	Reset bool         `form:"reset" json:"reset"`
}

type SettingSaved struct {
	Toast string       `json:"toast"`
	Row   SettingRow   `json:"row"`
	Undo  SettingWrite `json:"undo"`
}

func NewSettingsPage(values, defaults map[settings.Key]string) SettingsPage {
	return buildSettingsPage(settings.Sections, settings.Registry, values, defaults)
}

func buildSettingsPage(
	sections []settings.Section, defs []settings.Def, values, defaults map[settings.Key]string,
) SettingsPage {
	page := SettingsPage{Copy: settingsCopy(), Nav: []SettingsNavGroup{}}
	for _, sec := range sections {
		out := SettingsSection{ID: sec.ID, Label: sec.Label, Icon: sec.Icon, Groups: []SettingsGroup{}}
		for _, d := range defs {
			if d.Section != sec.ID {
				continue
			}
			out.addRow(d.Group, NewSettingRow(d, values[d.Key], defaults[d.Key]))
		}
		if len(out.Groups) == 0 {
			continue
		}
		if n := len(page.Nav); n > 0 && page.Nav[n-1].Group == sec.NavGroup {
			page.Nav[n-1].Sections = append(page.Nav[n-1].Sections, out)
			continue
		}
		page.Nav = append(page.Nav, SettingsNavGroup{Group: sec.NavGroup, Sections: []SettingsSection{out}})
	}
	return page
}

func (s *SettingsSection) addRow(group string, row SettingRow) {
	for i := range s.Groups {
		if s.Groups[i].Title == group {
			s.Groups[i].Rows = append(s.Groups[i].Rows, row)
			return
		}
	}
	s.Groups = append(s.Groups, SettingsGroup{Title: group, Rows: []SettingRow{row}})
}

func NewSettingRow(d settings.Def, text, dflt string) SettingRow {
	number, pct := option.None[int](), option.None[int]()
	if n, err := strconv.Atoi(text); err == nil {
		if d.Control == settings.ControlNumber {
			number = option.Some(n)
		}
		if d.Control == settings.ControlMeter {
			pct = option.Some(n)
		}
	}
	return SettingRow{
		Key: d.Key, Control: d.Control, Source: d.Source, Label: d.Label, Help: d.Help, Text: text,
		Number: number, On: option.None[bool](), Pct: pct,
		Slider: d.Slider, Min: d.Min, Max: d.Max, Unit: d.Unit, Off: d.Off,
		Options: nilToEmpty(d.Options), Mono: d.Mono, Keywords: nilToEmpty(d.Keywords),
		Default: dflt, CanReset: dflt != "",
	}
}

func nilToEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func settingsCopy() SettingsCopy {
	return SettingsCopy{
		Title:       "Settings",
		Back:        "Back to app",
		Search:      "Search settings",
		SearchCrumb: "Search",
		Result:      [2]string{"setting", "settings"},
		EmptyTitle:  "Nothing matches",
		EmptyHint:   "Try a word from a setting’s name, like “model”, “agents” or “pause”.",
		Clear:       "Clear the search",
		Undo:        "Undo",
		Undone:      "Put back",
		Gives:       "config.toml gives",
		Reset:       "Reset",
	}
}

// AgentCommandText joins argv for display.
func AgentCommandText(argv []string) string { return strings.Join(argv, " ") }
