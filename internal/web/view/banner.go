package view

import (
	"context"
	"fmt"

	"github.com/O-Marsters-1997/command-center/internal/config"
	"github.com/O-Marsters-1997/command-center/internal/plan"
	"github.com/O-Marsters-1997/command-center/internal/store"
)

type CheckStep struct {
	Label string         `json:"label"`
	Glyph plan.GlyphWord `json:"glyph"`
	Meta  string         `json:"meta"`
}

type Banner struct {
	Repo  string         `json:"repo"`
	State BannerState    `json:"state"`
	Glyph plan.GlyphWord `json:"glyph"`
	Text  string         `json:"text"`
	Steps []CheckStep    `json:"steps"`

	Defaults bool `json:"defaults"`
}

func UnreachableBanner() Banner {
	return Banner{Glyph: plan.GlyphFailed, Text: "Database unreachable.", Steps: []CheckStep{}}
}

func (b Banner) Polling() bool { return b.State == BannerCloning }

func (b Banner) CanTrack() bool { return b.State == BannerUntracked || b.State == BannerRefused }

func (b Banner) TrackLabel() string {
	if b.State == BannerRefused {
		return "Track again"
	}
	return "Track"
}

func (r *Reader) Banner(ctx context.Context, scope string) (Banner, error) {
	pending, err := r.store.TrackPending(ctx, scope)
	if err != nil {
		return Banner{}, fmt.Errorf("track pending: %w", err)
	}
	repos, err := r.store.Repos(ctx)
	if err != nil {
		return Banner{}, fmt.Errorf("load repos: %w", err)
	}
	repo, known := knownRepo(repos, scope)
	return bannerOf(scope, pending, repo, known), nil
}

func bannerOf(scope string, pending bool, repo store.Repo, known bool) Banner {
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

func bannerState(repo store.Repo) BannerState {
	switch repo.Phase {
	case plan.RepoReady:
		return BannerReady
	case plan.RepoRefused:
		return BannerRefused
	case plan.RepoCloning, plan.RepoPhaseUnknown:
		return BannerCloning
	}
	return BannerCloning
}

func bannerWords(state BannerState, repo store.Repo) (glyph plan.GlyphWord, text string) {
	switch state {
	case BannerCloning:
		return plan.GlyphRunning, "Checking the repo on GitHub, then cloning it."
	case BannerReady:
		if repo.SettingsSource == string(config.SourceFile) {
			return plan.GlyphDone, "Settings from .command-centre.toml on main."
		}
		return plan.GlyphDone, "No .command-centre.toml on main, so defaults are in use."
	case BannerRefused:
		return plan.GlyphFailed, repo.Refusal
	case BannerUnknown, BannerUntracked:
		return plan.GlyphReady, "Not tracked."
	}
	return plan.GlyphReady, "Not tracked."
}

func checkSteps(state BannerState, repo store.Repo) []CheckStep {
	refusalKind := repo.RefusalKind
	labels := []struct {
		label string
		kind  plan.RefusalKind
	}{
		{"clone", plan.RefusalClone},
		{"squash-only merges", plan.RefusalMergeSettings},
		{"default branch is main", plan.RefusalDefaultBranch},
		{"settings file", plan.RefusalSettingsParse},
	}
	order := []plan.RefusalKind{
		plan.RefusalMergeSettings, plan.RefusalDefaultBranch, plan.RefusalClone, plan.RefusalSettingsParse,
	}
	rank := func(kind plan.RefusalKind) int {
		for i, k := range order {
			if k == kind {
				return i
			}
		}
		return len(order)
	}
	steps := make([]CheckStep, 0, len(labels))
	for _, l := range labels {
		step := CheckStep{Label: l.label, Glyph: plan.GlyphReady, Meta: "Waiting"}
		switch {
		case state == BannerReady:
			step.Glyph, step.Meta = plan.GlyphDone, "Passed"
			if l.kind == plan.RefusalSettingsParse && repo.SettingsSource != string(config.SourceFile) {
				step.Meta = "Missing, defaults in use"
			}
		case state == BannerCloning:
			step.Glyph, step.Meta = plan.GlyphRunning, "Running…"
		case state == BannerRefused && rank(l.kind) < rank(refusalKind):
			step.Glyph, step.Meta = plan.GlyphDone, "Passed"
		case state == BannerRefused && l.kind == refusalKind:
			step.Glyph, step.Meta = plan.GlyphFailed, repo.Refusal
		case state == BannerRefused:
			step.Meta = "Skipped"
		}
		steps = append(steps, step)
	}
	return steps
}
