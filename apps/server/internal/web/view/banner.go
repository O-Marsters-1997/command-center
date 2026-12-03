package view

import (
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
)

type CheckStep struct {
	Label string           `json:"label"`
	Glyph derive.GlyphWord `json:"glyph"`
	Meta  string           `json:"meta"`
}

type Banner struct {
	Repo  string           `json:"repo"`
	State BannerState      `json:"state"`
	Glyph derive.GlyphWord `json:"glyph"`
	Text  string           `json:"text"`
	Steps []CheckStep      `json:"steps"`

	Defaults bool `json:"defaults"`
}

func UnreachableBanner() Banner {
	return Banner{Glyph: derive.GlyphFailed, Text: "Database unreachable.", Steps: []CheckStep{}}
}

func bannerOf(scope string, pending bool, repo repos.Repo, known bool) Banner {
	b := Banner{Repo: scope}
	switch {
	case pending:
		b.State = BannerCloning
	case !known:
		b.State = BannerUntracked
	default:
		b.Repo = repo.Name
		b.State = bannerState(repo)
	}
	b.Glyph, b.Text = bannerWords(b.State, repo)
	b.Steps = checkSteps(b.State, repo)
	b.Defaults = b.State == BannerReady && repo.SettingsSource != string(config.SourceFile)
	return b
}

func bannerState(repo repos.Repo) BannerState {
	switch repo.Phase {
	case derive.RepoReady:
		return BannerReady
	case derive.RepoRefused:
		return BannerRefused
	case derive.RepoCloning, derive.RepoPhaseUnknown:
		return BannerCloning
	}
	return BannerCloning
}

func bannerWords(state BannerState, repo repos.Repo) (glyph derive.GlyphWord, text string) {
	switch state {
	case BannerCloning:
		return derive.GlyphRunning, "Checking the repo on GitHub, then cloning it."
	case BannerReady:
		if repo.SettingsSource == string(config.SourceFile) {
			return derive.GlyphDone, "Settings from .command-centre.toml on main."
		}
		return derive.GlyphDone, "No .command-centre.toml on main, so defaults are in use."
	case BannerRefused:
		return derive.GlyphFailed, repo.Refusal
	case BannerUnknown, BannerUntracked:
		return derive.GlyphReady, "Not tracked."
	}
	return derive.GlyphReady, "Not tracked."
}

func checkSteps(state BannerState, repo repos.Repo) []CheckStep {
	refusalKind := repo.RefusalKind
	labels := []struct {
		label string
		kind  derive.RefusalKind
	}{
		{"clone", derive.RefusalClone},
		{"squash-only merges", derive.RefusalMergeSettings},
		{"default branch is main", derive.RefusalDefaultBranch},
		{"settings file", derive.RefusalSettingsParse},
	}
	order := []derive.RefusalKind{
		derive.RefusalMergeSettings, derive.RefusalDefaultBranch, derive.RefusalClone, derive.RefusalSettingsParse,
	}
	rank := func(kind derive.RefusalKind) int {
		for i, k := range order {
			if k == kind {
				return i
			}
		}
		return len(order)
	}
	steps := make([]CheckStep, 0, len(labels))
	for _, l := range labels {
		step := CheckStep{Label: l.label, Glyph: derive.GlyphReady, Meta: "Waiting"}
		switch {
		case state == BannerReady:
			step.Glyph, step.Meta = derive.GlyphDone, "Passed"
			if l.kind == derive.RefusalSettingsParse && repo.SettingsSource != string(config.SourceFile) {
				step.Meta = "Missing, defaults in use"
			}
		case state == BannerCloning:
			step.Glyph, step.Meta = derive.GlyphRunning, "Running…"
		case state == BannerRefused && rank(l.kind) < rank(refusalKind):
			step.Glyph, step.Meta = derive.GlyphDone, "Passed"
		case state == BannerRefused && l.kind == refusalKind:
			step.Glyph, step.Meta = derive.GlyphFailed, repo.Refusal
		case state == BannerRefused:
			step.Meta = "Skipped"
		}
		steps = append(steps, step)
	}
	return steps
}
