package view

func (r *Row) ShowQueuedSpawn() { r.showQueuedSpawn() }

func HideShipped(rows []Row, groups []RepoGroup) ([]RepoGroup, int) {
	return hideShipped(frame{rows: rows}, groups)
}

var (
	AttachDiffstat  = attachDiffstat
	DetailOf        = detailOf
	ApplyActivities = applyActivities
	BuildTray       = buildTray
	FeatureRecent   = featureRecent
	FeatureChoices  = featureChoices
	WaveLine        = waveLine
	FilterTabs      = filterTabs
	BuildStack      = buildStack
	BuildFloor      = buildFloor
	BuildQueue      = buildQueue
	FactoryKPIs     = factoryKPIs
	FactoryWaves    = factoryWaves
	BuildTree       = buildTree
	HunkGaps        = hunkGaps
	BarOf           = ChangedFile.bar
	DiffHashOf      = ChangedFile.diffHash
	ShortAge        = shortAge
	ReposSummary    = reposSummary
	SortedChecks    = sortedChecks
	PRStateLabel    = prStateLabel
	WeekShare       = weekShare
	MarkTurns       = markTurns
	CanLaunch       = canLaunch
)
