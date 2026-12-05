package repos

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

var repoName = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

type projectForm struct {
	Owner   string   `path:"owner"`
	Slug    string   `path:"name"`
	Name    string   `form:"name"`
	Repos   []string `form:"repo"`
	Project string   `form:"project"`
}

func (m *Module) createProject(ctx context.Context, f projectForm) (struct{}, error) {
	name, err := validProject(f)
	if err != nil {
		return struct{}{}, err
	}
	for _, repo := range f.Repos {
		if err := checkRepo(repo); err != nil {
			return struct{}{}, err
		}
	}
	tracked, err := m.Repos(ctx)
	if err != nil {
		return struct{}{}, err
	}
	for _, repo := range f.Repos {
		if !slices.ContainsFunc(tracked, func(r Repo) bool { return r.Name == repo }) {
			return struct{}{}, fmt.Errorf("repo %q: %w", repo, ErrNotFound)
		}
	}
	if err := m.CreateProject(ctx, NewProject{Name: name, At: m.deps.Clock.Now()}); err != nil {
		return struct{}{}, err
	}
	for _, repo := range f.Repos {
		if err := m.SetRepoProject(ctx, repo, name); err != nil {
			return struct{}{}, err
		}
	}
	return struct{}{}, nil
}

func (m *Module) editProject(ctx context.Context, f projectForm) (struct{}, error) {
	name, err := validProject(f)
	if err != nil {
		return struct{}{}, err
	}
	return struct{}{}, m.EditProject(ctx, f.Slug, name)
}

func (m *Module) deleteProject(ctx context.Context, f projectForm) (struct{}, error) {
	return struct{}{}, m.DeleteProject(ctx, f.Slug)
}

func (m *Module) setRepoProject(ctx context.Context, f projectForm) (struct{}, error) {
	repo := f.Owner + "/" + f.Slug
	if err := checkRepo(repo); err != nil {
		return struct{}{}, err
	}
	return struct{}{}, m.SetRepoProject(ctx, repo, strings.TrimSpace(f.Project))
}

func (m *Module) redirect(w http.ResponseWriter, r *http.Request, _ struct{}) error {
	m.deps.Publisher.Publish(stream.Projects)
	http.Redirect(w, r, returnPath(r.FormValue("return")), http.StatusSeeOther)
	return nil
}

func validProject(f projectForm) (string, error) {
	name := strings.TrimSpace(f.Name)
	if !ProjectNamePattern.MatchString(name) {
		return "", handlers.Errorf(http.StatusBadRequest, "project name %q is malformed", name)
	}
	return name, nil
}

func checkRepo(repo string) error {
	if !repoName.MatchString(repo) || slices.Contains(strings.Split(repo, "/"), "..") ||
		slices.Contains(strings.Split(repo, "/"), ".") {
		return handlers.Errorf(http.StatusBadRequest, "repo %q is not owner/name", repo)
	}
	return nil
}

func returnPath(back string) string {
	const fallback = "/repos"
	u, err := url.Parse(back)
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(back, "/") ||
		strings.HasPrefix(back, "//") || strings.Contains(back, `\`) || !strings.HasPrefix(u.Path, "/repos") {
		return fallback
	}
	for seg := range strings.SplitSeq(u.Path, "/") {
		if seg == "." || seg == ".." {
			return fallback
		}
	}
	return back
}
