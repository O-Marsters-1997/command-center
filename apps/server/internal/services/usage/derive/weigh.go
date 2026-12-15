package derive

import (
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func SumWeight(requests []spend.Request, start, end time.Time) float64 {
	var total float64
	for _, r := range requests {
		if r.At.Before(start) || !r.At.Before(end) {
			continue
		}
		total += spend.WeightOf(r)
	}
	return total
}
