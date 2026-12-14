package view

type DaemonState string

const (
	DaemonUp      DaemonState = "up"
	DaemonDown    DaemonState = "down"
	DaemonWaiting DaemonState = "waiting"
)

type Status struct {
	State       DaemonState `json:"state"`
	Build       string      `json:"build"`        // the Daemon's; "" when down
	ClientBuild string      `json:"client_build"` // filled by the client
	Seq         uint64      `json:"seq"`
	URL         string      `json:"url"`
}
