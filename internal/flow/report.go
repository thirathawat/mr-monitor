// Package flow measures how fast the merge requests of a person get merged.
package flow

import (
	"cmp"
	"context"
	"slices"
	"time"
)

// maxSlowest is how many of the slowest merges a report lists.
const maxSlowest = 5

// MergeRequest is a merge request that the viewer wrote.
type MergeRequest struct {
	ID int64
	// Project is the path of the project with its groups, and IID the number of
	// the merge request in it.
	Project   string
	IID       int
	Title     string
	URL       string
	IsDraft   bool
	CreatedAt time.Time
	// MergedAt is zero while the merge request is open.
	MergedAt time.Time
}

// TimeToMerge returns the time between opening and merging a merged one. Time as
// a draft counts too.
func (m MergeRequest) TimeToMerge() time.Duration { return m.MergedAt.Sub(m.CreatedAt) }

// Source reads the merge requests that the viewer wrote.
type Source interface {
	// FetchMerged returns those merged at since or later.
	FetchMerged(ctx context.Context, since time.Time) ([]MergeRequest, error)
	// FetchUnmerged returns the open ones.
	FetchUnmerged(ctx context.Context) ([]MergeRequest, error)
}

// Report is what happened in a period of whole days that ends today.
type Report struct {
	Current Summary
	// Previous is about the same number of days before the period.
	Previous Summary
	// Days holds every day of the period, also one without a merge.
	Days []Day
	// Slowest are the merges of the period that took longest.
	Slowest []MergeRequest
	// Aging are the open ones, except drafts, that are older than three quarters
	// of the merges of the period took. The oldest comes first.
	Aging []MergeRequest
}

// Summary describes the merges of a period. Without a merge, the durations are
// zero and mean nothing.
type Summary struct {
	Count  int
	Median time.Duration
	P75    time.Duration
}

// Day is a day with the number of its merges.
type Day struct {
	// Date is midnight in UTC, whatever the time zone of the report.
	Date  time.Time
	Count int
}

// Reporter reports about the merge requests of one viewer.
type Reporter struct {
	source Source
}

// NewReporter returns a reporter about the viewer whom source reads for.
func NewReporter(source Source) *Reporter {
	return &Reporter{source: source}
}

// Report describes the last days up to now. The time zone of now tells on which
// day a merge was.
func (r *Reporter) Report(ctx context.Context, days int, now time.Time) (Report, error) {
	today := dateOf(now, now.Location())
	start := today.AddDate(0, 0, 1-days)
	previousStart := start.AddDate(0, 0, -days)

	// Dates are in UTC, and no time zone is a whole day from it.
	merged, err := r.source.FetchMerged(ctx, previousStart.AddDate(0, 0, -1))
	if err != nil {
		return Report{}, err
	}
	unmerged, err := r.source.FetchUnmerged(ctx)
	if err != nil {
		return Report{}, err
	}

	var current, previous []MergeRequest
	counts := map[time.Time]int{}
	for _, mergeRequest := range merged {
		date := dateOf(mergeRequest.MergedAt, now.Location())
		counts[date]++
		switch {
		case !date.Before(start):
			current = append(current, mergeRequest)
		case !date.Before(previousStart):
			previous = append(previous, mergeRequest)
		}
	}
	report := Report{
		Current:  summarize(current),
		Previous: summarize(previous),
		Slowest:  findSlowest(current),
	}
	for date := start; !date.After(today); date = date.AddDate(0, 0, 1) {
		report.Days = append(report.Days, Day{
			Date:  date,
			Count: counts[date],
		})
	}
	if report.Current.Count > 0 {
		report.Aging = findOlder(unmerged, now.Add(-report.Current.P75))
	}
	return report, nil
}

// dateOf returns the date at a moment in zone, as its midnight in UTC. Some zones
// have days of 23 hours or without a midnight.
func dateOf(moment time.Time, zone *time.Location) time.Time {
	year, month, day := moment.In(zone).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func summarize(merged []MergeRequest) Summary {
	if len(merged) == 0 {
		return Summary{}
	}
	durations := make([]time.Duration, 0, len(merged))
	for _, mergeRequest := range merged {
		durations = append(durations, mergeRequest.TimeToMerge())
	}
	slices.Sort(durations)
	return Summary{
		Count:  len(durations),
		Median: quantile(durations, 0.5),
		P75:    quantile(durations, 0.75),
	}
}

// quantile returns the value below which this share of the sorted durations lies,
// between two neighbours in proportion. There has to be at least one.
func quantile(sorted []time.Duration, share float64) time.Duration {
	position := share * float64(len(sorted)-1)
	index := int(position)
	if index == len(sorted)-1 {
		return sorted[index]
	}
	step := sorted[index+1] - sorted[index]
	return sorted[index] + time.Duration((position-float64(index))*float64(step))
}

func findSlowest(merged []MergeRequest) []MergeRequest {
	sorted := slices.SortedStableFunc(slices.Values(merged), func(a, b MergeRequest) int {
		return cmp.Compare(b.TimeToMerge(), a.TimeToMerge())
	})
	return sorted[:min(maxSlowest, len(sorted))]
}

// findOlder returns those of the open merge requests that were ready for others
// and created before limit, the oldest first.
func findOlder(open []MergeRequest, limit time.Time) []MergeRequest {
	var older []MergeRequest
	for _, mergeRequest := range open {
		if !mergeRequest.IsDraft && mergeRequest.CreatedAt.Before(limit) {
			older = append(older, mergeRequest)
		}
	}
	slices.SortStableFunc(older, func(a, b MergeRequest) int { return a.CreatedAt.Compare(b.CreatedAt) })
	return older
}
