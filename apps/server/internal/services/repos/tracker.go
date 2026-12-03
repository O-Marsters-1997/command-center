package repos

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type ImportOffer struct {
	Feature  string
	Imported bool
	Tickets  int
}

func (m *Module) FeatureTickets(
	ctx context.Context, feature, onlyRepo string, settings map[string]derive.RepoSettings,
) ([]reconcile.ImportedTicket, error) {
	ready, err := m.readyRepos(ctx)
	if err != nil {
		return nil, err
	}
	var matched []reconcile.ImportedTicket
	for _, r := range ready {
		if onlyRepo != "" && r.Name != onlyRepo {
			continue
		}
		kind := trackerKind(settings, r.Name)
		src, ok, err := tracker.ForRemote(m.deps.Resolve, tracker.Kind(kind), repo.NormaliseRemote(r.Remote))
		if err != nil {
			return nil, fmt.Errorf("import %s: %w", feature, err)
		}
		if !ok {
			continue
		}
		tickets, err := src.Tickets(ctx, feature)
		if err != nil {
			return nil, fmt.Errorf("import %s from %s: %w", feature, r.Name, err)
		}
		for _, t := range tickets {
			matched = append(matched, reconcile.ImportedTicket{
				URL: t.URL, Title: t.Title, Body: t.Body, Status: t.Status, BlockedBy: t.BlockedBy,
				Branch: tracker.BranchSlug(t.Number, t.Title), Repo: r.Name, Source: kind,
			})
		}
	}
	return matched, nil
}

func (m *Module) ImportOffers(
	ctx context.Context, settings map[string]derive.RepoSettings, tickets []reconcile.Ticket,
) (map[string][]ImportOffer, error) {
	ready, err := m.readyRepos(ctx)
	if err != nil {
		return nil, err
	}
	type repoFeature struct{ repo, feature string }
	imported := map[repoFeature]bool{}
	for _, t := range tickets {
		imported[repoFeature{t.Repo, t.Feature}] = true
	}

	offers := make(map[string][]ImportOffer, len(ready))
	var errs error
	for _, r := range ready {
		src, ok, err := tracker.ForRemote(
			m.deps.Resolve, tracker.Kind(trackerKind(settings, r.Name)), repo.NormaliseRemote(r.Remote),
		)
		if err != nil {
			errs = errors.Join(errs, fmt.Errorf("repo %s: %w", r.Name, err))
			continue
		}
		if !ok {
			continue
		}
		features, err := src.Features(ctx)
		if err != nil {
			errs = errors.Join(errs, fmt.Errorf("list features for %s: %w", r.Name, err))
			continue
		}
		for _, f := range features {
			offer := ImportOffer{Feature: string(f), Imported: imported[repoFeature{r.Name, string(f)}]}
			if !offer.Imported {
				found, err := src.Tickets(ctx, string(f))
				if err != nil {
					errs = errors.Join(errs, fmt.Errorf("read %s tickets of %s: %w", f, r.Name, err))
					continue
				}
				offer.Tickets = len(found)
			}
			offers[r.Name] = append(offers[r.Name], offer)
		}
	}
	return offers, errs
}

func (m *Module) readyRepos(ctx context.Context) ([]Repo, error) {
	all, err := m.Repos(ctx)
	if err != nil {
		return nil, fmt.Errorf("list ready repos: %w", err)
	}
	return slices.DeleteFunc(all, func(r Repo) bool { return r.Phase != repo.Ready }), nil
}

func trackerKind(settings map[string]derive.RepoSettings, name string) string {
	if s, ok := settings[name]; ok {
		return s.Tracker
	}
	return derive.TrackerGitHub
}
