package derive

import "time"

type SpendDay struct {
	Day time.Time
	USD float64
}

func SpendSeries(days []SpendDay, since, until time.Time) []SpendDay {
	byDay := make(map[time.Time]float64, len(days))
	for _, d := range days {
		byDay[d.Day] += d.USD
	}
	var series []SpendDay
	for day := since; !day.After(until); day = day.AddDate(0, 0, 1) {
		series = append(series, SpendDay{Day: day, USD: byDay[day]})
	}
	return series
}
