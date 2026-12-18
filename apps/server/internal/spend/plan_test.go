package spend_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func TestFactorFor(t *testing.T) {
	t.Parallel()
	thin := spend.Result{Factor: 0.5, Samples: spend.MinSamples - 1}
	enough := spend.Result{Factor: 0.5, Samples: spend.MinSamples}
	tests := []struct {
		name   string
		window spend.Window
		fit    spend.Result
		plan   option.Option[spend.Plan]
		want   spend.Factor
	}{
		{"no plan and a thin fit calibrates", spend.SevenDay, thin, option.None[spend.Plan](),
			spend.Factor{Basis: spend.Calibrating, Samples: thin.Samples}},
		{"Pro estimates $50 a week", spend.SevenDay, thin, option.Some(spend.Pro),
			spend.Factor{Value: 1.0 / 50, Basis: spend.Estimated, Samples: thin.Samples}},
		{"Max 5x estimates $250 a week", spend.SevenDay, spend.Result{}, option.Some(spend.Max5x),
			spend.Factor{Value: 1.0 / 250, Basis: spend.Estimated}},
		{"Max 20x estimates $1000 a week", spend.SevenDay, spend.Result{}, option.Some(spend.Max20x),
			spend.Factor{Value: 1.0 / 1000, Basis: spend.Estimated}},
		{"the fit replaces the prior at MinSamples", spend.SevenDay, enough, option.Some(spend.Pro),
			spend.Factor{Value: 0.5, Basis: spend.Fitted, Samples: enough.Samples}},
		{"the fit stands without a plan", spend.SevenDay, enough, option.None[spend.Plan](),
			spend.Factor{Value: 0.5, Basis: spend.Fitted, Samples: enough.Samples}},
		{"the five-hour window has no prior", spend.FiveHour, thin, option.Some(spend.Pro),
			spend.Factor{Basis: spend.Calibrating, Samples: thin.Samples}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := spend.FactorFor(tt.window, tt.fit, tt.plan); got != tt.want {
				t.Errorf("FactorFor(%s, %+v, %v) = %+v, want %+v", tt.window, tt.fit, tt.plan, got, tt.want)
			}
		})
	}
}
