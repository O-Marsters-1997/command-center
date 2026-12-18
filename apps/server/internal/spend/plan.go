package spend

import "github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"

type Plan string

const (
	Pro    Plan = "Pro"
	Max5x  Plan = "Max 5x"
	Max20x Plan = "Max 20x"
)

func Plans() []Plan { return []Plan{Pro, Max5x, Max20x} }

func ParsePlan(s string) (Plan, bool) {
	for _, p := range Plans() {
		if string(p) == s {
			return p, true
		}
	}
	return "", false
}

const proWeeklyUSD = 50

// Max gives 5x or 20x Pro's usage and no plan publishes a dollar figure: https://claude.com/pricing
var priors = map[Window]map[Plan]float64{
	SevenDay: {Pro: 1.0 / proWeeklyUSD, Max5x: 1.0 / (5 * proWeeklyUSD), Max20x: 1.0 / (20 * proWeeklyUSD)},
}

type Basis string

const (
	Calibrating Basis = "calibrating"
	Estimated   Basis = "estimated"
	Fitted      Basis = "fitted"
)

type Factor struct {
	Value   float64
	Basis   Basis
	Samples int
}

func (f Factor) Known() bool { return f.Basis == Fitted || f.Basis == Estimated }

func FactorFor(w Window, fit Result, plan option.Option[Plan]) Factor {
	if fit.Samples >= MinSamples {
		return Factor{Value: fit.Factor, Basis: Fitted, Samples: fit.Samples}
	}
	if prior, ok := priors[w][plan.UnwrapOr("")]; ok {
		return Factor{Value: prior, Basis: Estimated, Samples: fit.Samples}
	}
	return Factor{Basis: Calibrating, Samples: fit.Samples}
}
