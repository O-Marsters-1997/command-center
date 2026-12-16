package transcripts

import (
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
)

type LogFilter string

const (
	LogFilterUnknown LogFilter = ""
	LogAll           LogFilter = "all"
	LogSkills        LogFilter = "skills"
	LogTools         LogFilter = "tools"
	LogFails         LogFilter = "fails"
)

var allLogFilters = []LogFilter{LogAll, LogSkills, LogTools, LogFails}

func ParseLogFilter(s string) LogFilter {
	if f := LogFilter(s); slices.Contains(allLogFilters, f) {
		return f
	}
	return LogAll
}

func KindShown(mode LogFilter, k agentlog.Kind) bool {
	switch mode {
	case LogSkills:
		return k == agentlog.Skill
	case LogTools:
		return k == agentlog.Tool || k == agentlog.File || k == agentlog.Cmd || k == agentlog.Commit
	case LogFails:
		return k == agentlog.Fail
	case LogFilterUnknown, LogAll:
	}
	return true
}

func EventShown(mode LogFilter, e agentlog.Event) bool {
	if e.Kind == agentlog.Cmd && mode == LogFails {
		return cmdFailed(e)
	}
	return KindShown(mode, e.Kind)
}

var shownRecords = []reconcile.EventKind{
	reconcile.EventPRMerged, reconcile.EventPROpened, reconcile.EventChecksLanded,
	reconcile.EventRunLaunched, reconcile.EventPushed, reconcile.EventRunDisposed,
	reconcile.EventStateEntered,
}

func RecordShown(e reconcile.Event) bool {
	return slices.Contains(shownRecords, e.Kind)
}

func RecordOf(e reconcile.Event) agentlog.Event {
	return agentlog.Event{Kind: agentlog.Record, Tool: string(e.Kind), Detail: e.Detail}
}
