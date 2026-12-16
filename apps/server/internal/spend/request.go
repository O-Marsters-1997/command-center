package spend

import (
	"strings"
	"time"
)

type Window string

const (
	FiveHour Window = "five_hour"
	SevenDay Window = "seven_day"
)

type Request struct {
	At           time.Time
	Model        string
	Input        int64
	CacheWrite5m int64
	CacheWrite1h int64
	CacheRead    int64
	Output       int64
}

type Reading struct {
	At          time.Time
	Window      Window
	Utilization float64
	ResetsAt    time.Time
}

type Rates struct {
	Input, CacheWrite5m, CacheWrite1h, CacheRead, Output float64
}

var Multipliers = Rates{Input: 1, CacheWrite5m: 1.25, CacheWrite1h: 2, CacheRead: 0.1, Output: 5}

func (r Rates) Scale(input float64) Rates {
	return Rates{
		Input: r.Input * input, CacheWrite5m: r.CacheWrite5m * input, CacheWrite1h: r.CacheWrite1h * input,
		CacheRead: r.CacheRead * input, Output: r.Output * input,
	}
}

var modelPrices = map[string]float64{
	"sonnet": 6.40e-6,
	"opus":   19.20e-6,
	"haiku":  1.28e-6,
}

func WeightOf(r Request) float64 {
	price := modelPrices["sonnet"]
	for tier, p := range modelPrices {
		if strings.Contains(r.Model, tier) {
			price = p
			break
		}
	}
	return Weight(r, Multipliers.Scale(price))
}

func Weight(r Request, rates Rates) float64 {
	return float64(r.Input)*rates.Input + float64(r.CacheWrite5m)*rates.CacheWrite5m +
		float64(r.CacheWrite1h)*rates.CacheWrite1h + float64(r.CacheRead)*rates.CacheRead +
		float64(r.Output)*rates.Output
}
