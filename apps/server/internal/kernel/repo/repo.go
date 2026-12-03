package repo

import (
	"fmt"
	"slices"
	"strings"
)

type Phase string

const (
	PhaseUnknown Phase = ""
	Cloning      Phase = "cloning"
	Ready        Phase = "ready"
	Refused      Phase = "refused"
)

type RefusalKind string

const (
	RefusalUnknown       RefusalKind = ""
	RefusalMergeSettings RefusalKind = "merge_settings"
	RefusalDefaultBranch RefusalKind = "default_branch"
	RefusalClone         RefusalKind = "clone"
	RefusalSettingsParse RefusalKind = "settings_parse"
)

const DefaultBaseBranch = "main"

var (
	allPhases       = []Phase{Cloning, Ready, Refused}
	allRefusalKinds = []RefusalKind{RefusalMergeSettings, RefusalDefaultBranch, RefusalClone, RefusalSettingsParse}
)

func AllRefusalKinds() []RefusalKind { return slices.Clone(allRefusalKinds) }

func ParsePhase(s string) (Phase, error) { return parseMember("repo phase", s, allPhases) }

func ParseRefusalKind(s string) (RefusalKind, error) {
	return parseMember("refusal kind", s, allRefusalKinds)
}

func parseMember[T ~string](name, s string, set []T) (T, error) {
	if v := T(s); slices.Contains(set, v) {
		return v, nil
	}
	var zero T
	return zero, fmt.Errorf("unknown %s %q", name, s)
}

type MergeSettings struct {
	AllowMergeCommit bool
	AllowRebaseMerge bool
	DefaultBranch    string
}

func Refusal(s MergeSettings) (kind RefusalKind, reason string) {
	switch {
	case s.AllowMergeCommit:
		return RefusalMergeSettings, "repo allows merge commits (allow_merge_commit=true): " +
			"command-centre requires squash-only merges"
	case s.AllowRebaseMerge:
		return RefusalMergeSettings, "repo allows rebase merges (allow_rebase_merge=true): " +
			"command-centre requires squash-only merges"
	case s.DefaultBranch != DefaultBaseBranch:
		return RefusalDefaultBranch, fmt.Sprintf("default branch is `%s`, not `%s`; rename it on GitHub, "+
			"then Track again.", s.DefaultBranch, DefaultBaseBranch)
	}
	return "", ""
}

func NormaliseRemote(url string) string {
	return strings.ToLower(hostPath(url))
}

func FullName(remote string) (string, error) {
	host, fullName, _ := strings.Cut(hostPath(remote), "/")
	owner, name, ok := strings.Cut(fullName, "/")
	if !ok || host == "" || !pathSegment(owner) || !pathSegment(name) ||
		strings.Contains(name, "/") || strings.HasSuffix(name, ".git") {
		return "", fmt.Errorf("remote %q does not name an owner/name repository", remote)
	}
	return fullName, nil
}

func pathSegment(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.Contains(s, `\`)
}

func hostPath(url string) string {
	url = strings.TrimSpace(url)
	url = strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git")

	if scheme := strings.Index(url, "://"); scheme >= 0 {
		url = url[scheme+3:]
	} else if colon := strings.Index(url, ":"); colon >= 0 && !strings.Contains(url[:colon], "/") {
		url = url[:colon] + "/" + url[colon+1:]
	}
	if at := strings.Index(url, "@"); at >= 0 {
		url = url[at+1:]
	}
	return strings.TrimSuffix(url, "/")
}
