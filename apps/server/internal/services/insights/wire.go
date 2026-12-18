package insights

import "github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"

type ChartWire struct {
	Unit        string       `json:"unit"`
	View        derive.View  `json:"view"`
	Dots        []DotWire    `json:"dots"`
	Buckets     []BucketWire `json:"buckets"`
	RangeMedian float64      `json:"range_median"`
}

type SpendWire struct {
	Unit string         `json:"unit"`
	Days []SpendDayWire `json:"days"`
}

type SpendDayWire struct {
	Start string  `json:"start"`
	Value float64 `json:"value"`
	USD   float64 `json:"usd"`
}

type DotWire struct {
	Ticket   string  `json:"ticket"`
	Title    string  `json:"title"`
	Href     string  `json:"href"`
	MergedAt string  `json:"merged_at"`
	Value    float64 `json:"value"`
	Rolling  float64 `json:"rolling"`
}

type BucketWire struct {
	Start  string  `json:"start"`
	Median float64 `json:"median"`
	N      int     `json:"n"`
}

type ReworkWire struct {
	Metric    derive.ReworkMetric `json:"metric"`
	Weeks     []ReworkWeekWire    `json:"weeks"`
	Histogram []BucketWire        `json:"histogram"`
}

type ReworkWeekWire struct {
	Start string `json:"start"`
	Hit   int    `json:"hit"`
	Miss  int    `json:"miss"`
}

type TicketChartWire struct {
	Steps []struct {
		At     string `json:"at"`
		Tokens int64  `json:"tokens"`
	} `json:"steps"`
}
