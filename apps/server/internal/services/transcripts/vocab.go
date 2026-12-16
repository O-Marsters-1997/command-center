package transcripts

import (
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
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

func KindShown(mode LogFilter, k harness.Kind) bool {
	switch mode {
	case LogSkills:
		return k == harness.EventSkill
	case LogTools:
		return k == harness.EventTool || k == harness.EventFile || k == harness.EventCmd || k == harness.EventCommit
	case LogFails:
		return k == harness.EventFail
	case LogFilterUnknown, LogAll:
	}
	return true
}

func EventShown(mode LogFilter, e harness.Event) bool {
	if e.Kind == harness.EventCmd && mode == LogFails {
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

func RecordOf(e reconcile.Event) harness.Event {
	return harness.Event{Kind: harness.EventRecord, Tool: string(e.Kind), Detail: e.Detail}
}
