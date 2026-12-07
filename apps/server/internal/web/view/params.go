package view

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
)

type Params struct {
	Log     transcripts.LogFilter `json:"log"`
	Repo    string                `json:"repo"`
	Project string                `json:"project"`
	Feature string                `json:"feature"`
	Filter  SectionKey            `json:"filter"`
	All     bool                  `json:"all"`
	Shipped bool                  `json:"shipped"`
	Range   DoneRange             `json:"range"`
	Q       string                `json:"q"`
	Page    int                   `json:"page"`
}

func ParseParams(q url.Values) Params {
	page, _ := strconv.Atoi(q.Get("page"))
	return Params{
		Log:  transcripts.ParseLogFilter(q.Get("log")),
		Repo: q.Get("repo"), Project: q.Get("project"), Feature: q.Get("feature"),
		Filter: normalizeFilter(q.Get("filter")), All: q.Get("all") == "1",
		Shipped: q.Get("shipped") == "1",
		Range:   normalizeRange(q.Get("range")), Q: strings.TrimSpace(q.Get("q")), Page: max(page, 0),
	}
}

func normalizeFilter(filter string) SectionKey {
	key := SectionKey(filter)
	if slices.Contains(allSectionKeys, key) {
		return key
	}
	return SectionUnknown
}

func (v Params) Scoped(
	repos []repos.Repo, projects []repos.Project, tickets []reconcile.Ticket,
) (Params, repos.Project) {
	project := normalizeProjectScope(v.Project, projects)
	v.Repo = normalizeRepoScope(v.Repo, repos)
	v.Project = project.Name
	v.Feature = normalizeFeatureScope(v.Feature, distinctFeatures(tickets))
	return v, project
}

func normalizeRepoScope(repo string, tracked []repos.Repo) string {
	i := slices.IndexFunc(tracked, func(r repos.Repo) bool { return strings.EqualFold(r.Name, repo) })
	if i < 0 || repo == "" {
		return ""
	}
	return tracked[i].Name
}

func normalizeProjectScope(project string, projects []repos.Project) repos.Project {
	i := slices.IndexFunc(projects, func(p repos.Project) bool { return strings.EqualFold(p.Name, project) })
	if i < 0 || project == "" {
		return repos.Project{}
	}
	return projects[i]
}

func normalizeFeatureScope(feature string, fleetFeatures []string) string {
	if slices.Contains(fleetFeatures, feature) {
		return feature
	}
	return ""
}

func (v Params) Query() string {
	q := url.Values{}
	if v.All {
		q.Set("all", "1")
	}
	if v.Shipped {
		q.Set("shipped", "1")
	}
	if v.Filter != SectionUnknown {
		q.Set("filter", string(v.Filter))
	}
	if v.Feature != "" {
		q.Set("feature", v.Feature)
	}
	if v.Log != transcripts.LogFilterUnknown && v.Log != transcripts.LogAll {
		q.Set("log", string(v.Log))
	}
	if v.Repo != "" {
		q.Set("repo", v.Repo)
	}
	if v.Project != "" {
		q.Set("project", v.Project)
	}
	if v.Range != "" && v.Range != DoneRange30d {
		q.Set("range", string(v.Range))
	}
	if v.Q != "" {
		q.Set("q", v.Q)
	}
	if v.Page > 1 {
		q.Set("page", strconv.Itoa(v.Page))
	}
	return q.Encode()
}

func (v Params) withScope(path string) string {
	return withQuery(path, Params{Project: v.Project}.Query())
}

func (v Params) BoardPath() string { return withQuery("/board", v.Query()) }
func (v Params) verbPath() string  { return withQuery("/api/verb", v.Query()) }

func (v Params) PagePath() string {
	rest := v
	switch {
	case v.All:
		rest.All = false
		return withQuery(ticketsPath, rest.Query())
	case v.Repo != "":
		rest.Repo = ""
		return withQuery(RepoPath(v.Repo), rest.Query())
	case v.Feature != "":
		rest.Feature = ""
		return withQuery(FeaturePath(v.Feature), rest.Query())
	default:
		return withQuery(ticketsPath, v.Query())
	}
}

func FeaturePath(feature string) string { return "/f/" + url.PathEscape(feature) }

func FeatureGraphPath(feature string) string { return FeaturePath(feature) + "/graph" }

func FeatureLaunchPath(feature string) string { return FeaturePath(feature) + "/launch" }

func withQuery(path, query string) string {
	if query == "" {
		return path
	}
	return path + "?" + query
}
