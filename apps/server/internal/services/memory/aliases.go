package memory

import derive "github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/derive"

type (
	Breakdown  = derive.Breakdown
	Bucket     = derive.Bucket
	BucketPeak = derive.BucketPeak
	Culprit    = derive.Culprit
	Preset     = derive.Preset
	ProcFact   = derive.ProcFact
	RunPeak    = derive.RunPeak
	RunShare   = derive.RunShare
	Sample     = derive.Sample
	SampleID   = derive.SampleID
	Window     = derive.Window
)

const (
	Preset1h       = derive.Preset1h
	Preset6h       = derive.Preset6h
	Preset24h      = derive.Preset24h
	Preset7d       = derive.Preset7d
	SampleInterval = derive.SampleInterval
	SpikeRatio     = derive.SpikeRatio
	MinSpan        = derive.MinSpan
	MaxSpan        = derive.MaxSpan
	ZoomFactor     = derive.ZoomFactor
)

var (
	BreakdownOf  = derive.BreakdownOf
	Buckets      = derive.Buckets
	CulpritOf    = derive.CulpritOf
	ParseWindow  = derive.ParseWindow
	PresetWindow = derive.PresetWindow
	Select       = derive.Select
)
