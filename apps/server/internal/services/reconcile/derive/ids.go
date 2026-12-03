package derive

import (
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"
)

type (
	TicketURL = kernel.TicketURL
	SHA       = kernel.SHA
	RunID     = kernel.RunID
	BranchRef = kernel.BranchRef
)

var TicketURLs = kernel.TicketURLs

func joinURLs(urls []TicketURL) string {
	parts := make([]string, len(urls))
	for i, u := range urls {
		parts[i] = string(u)
	}
	return strings.Join(parts, ", ")
}
