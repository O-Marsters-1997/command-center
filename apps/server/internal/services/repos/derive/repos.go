package derive

import (
	"regexp"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"
)

type Repo struct {
	Name           string
	Remote         string
	Phase          repo.Phase
	RefusalKind    repo.RefusalKind
	Refusal        string
	SettingsSource string
	SettingsReadAt time.Time
	TrackedAt      time.Time
	Project        string
	Hue            int
	SeedPath       string
}

type Project struct {
	Name  string
	Hue   int
	Repos []string
}

type NewProject struct {
	Name  string
	Hue   int
	Repos []string
	At    time.Time
}

const (
	MinHue = 1
	MaxHue = 3
)

var ProjectNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,39}$`)

var (
	ErrProjectExists  = apperr.Conflict("a project with that name already exists")
	ErrInvalidProject = apperr.Invalid("invalid project")
	ErrNotFound       = apperr.NotFound("not found")
)

func ValidProject(name string, hue int) bool {
	return ProjectNamePattern.MatchString(name) && hue >= MinHue && hue <= MaxHue
}

func Group(projects []Project, repos []Repo) []Project {
	index := make(map[string]int, len(projects))
	for i, p := range projects {
		index[p.Name] = i
	}
	for _, r := range repos {
		if i, ok := index[r.Project]; ok {
			projects[i].Repos = append(projects[i].Repos, r.Name)
		}
	}
	return projects
}
