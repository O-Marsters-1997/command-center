package client

// ExitCode is a ccx process exit status.
type ExitCode int

const (
	ExitOK      ExitCode = 0
	ExitUsage   ExitCode = 1
	ExitDown    ExitCode = 2
	ExitWaiting ExitCode = 3
	ExitRefused ExitCode = 4
)

// Error is what a failed command prints on stdout under --json; stderr gets Message.
type Error struct {
	Code    ExitCode `json:"code"`
	Message string   `json:"error"`
}

func (e *Error) Error() string { return e.Message }
