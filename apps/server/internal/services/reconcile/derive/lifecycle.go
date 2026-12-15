package derive

type Lifecycle string

const (
	LifecycleBlocked       Lifecycle = "blocked"
	LifecycleReady         Lifecycle = "ready"
	LifecycleBuilding      Lifecycle = "building"
	LifecycleBuilt         Lifecycle = "built"
	LifecycleAwaitingRaise Lifecycle = "awaiting_raise"
	LifecycleInReview      Lifecycle = "in_review"
	LifecycleParked        Lifecycle = "parked"
	LifecycleSettled       Lifecycle = "settled"
)

var lifecycleLabels = map[Lifecycle]string{
	LifecycleBlocked:       "Blocked",
	LifecycleReady:         "Ready",
	LifecycleBuilding:      "Building",
	LifecycleBuilt:         "Built",
	LifecycleAwaitingRaise: "Awaiting raise",
	LifecycleInReview:      "In review",
	LifecycleParked:        "Parked",
	LifecycleSettled:       "Settled",
}

func (l Lifecycle) Label() string { return lifecycleLabels[l] }

func AllLifecycles() []Lifecycle {
	return []Lifecycle{
		LifecycleBlocked, LifecycleReady, LifecycleBuilding, LifecycleBuilt,
		LifecycleAwaitingRaise, LifecycleInReview, LifecycleParked, LifecycleSettled,
	}
}
