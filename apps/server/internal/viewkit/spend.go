package viewkit

import (
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

type Spend struct {
	Pct         string `json:"pct"`
	USD         string `json:"usd"`
	Estimated   bool   `json:"estimated"`
	Calibrating bool   `json:"calibrating"`
}

func SpendOf(usd float64, week spend.Factor) Spend {
	s := Spend{
		Pct: "Calibrating", USD: fmt.Sprintf("$%.2f", usd),
		Estimated: week.Basis == spend.Estimated, Calibrating: !week.Known(),
	}
	if s.Calibrating {
		return s
	}
	s.Pct = WeekPct(spend.PctWeek(usd, week.Value))
	if s.Estimated {
		s.Pct = "~" + s.Pct
	}
	return s
}

func WeekPct(pct float64) string {
	if pct < 1 {
		return fmt.Sprintf("%.2f%%", pct)
	}
	return fmt.Sprintf("%.1f%%", pct)
}

func (s Spend) Line() string {
	if s.Calibrating {
		return s.USD + " (calibrating)"
	}
	return s.Pct + " of the week (" + s.USD + ")"
}
