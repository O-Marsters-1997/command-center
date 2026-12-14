package web

import (
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func (s *Server) handleRepoMatch(w http.ResponseWriter, r *http.Request) error {
	dir := r.URL.Query().Get("dir")
	if !filepath.IsAbs(dir) {
		return handlers.Errorf(http.StatusBadRequest, "dir %q is not an absolute path", dir)
	}
	home := "http://" + r.Host + "/"
	match := view.RepoMatch{URL: home}
	if s.repos != nil {
		tracked, err := s.repos.Repos(r.Context())
		if err != nil {
			return fmt.Errorf("list tracked repos: %w", err)
		}
		if origin, err := git.OriginURL(r.Context(), dir); err == nil {
			for _, t := range tracked {
				if git.SameRemote(origin, t.Remote) {
					match = view.RepoMatch{Repo: t.Name, URL: "http://" + r.Host + view.RepoPath(t.Name)}
					break
				}
			}
		}
	}
	return writeJSON(w, match)
}
