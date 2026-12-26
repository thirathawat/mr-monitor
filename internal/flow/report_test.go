package flow

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

type sourceStub struct {
	merged    []MergeRequest
	open      []MergeRequest
	err       error
	gotOldest time.Time
}

func (s *sourceStub) FetchMerged(_ context.Context, since time.Time) ([]MergeRequest, error) {
	s.gotOldest = since
	return s.merged, s.err
}

func (s *sourceStub) FetchUnmerged(context.Context) ([]MergeRequest, error) { return s.open, nil }

// merged returns a merge request that took this long until it was merged.
func merged(id int64, at time.Time, took time.Duration) MergeRequest {
	return MergeRequest{
		ID:        id,
		CreatedAt: at.Add(-took),
		MergedAt:  at,
	}
}

func ids(mergeRequests []MergeRequest) []int64 {
	list := []int64{}
	for _, mergeRequest := range mergeRequests {
		list = append(list, mergeRequest.ID)
	}
	return list
}

func TestReportComparesThePeriodWithTheOneBefore(t *testing.T) {
	bangkok := time.FixedZone("ICT", 7*60*60)
	// In UTC, it is still the day before.
	now := time.Date(2026, 3, 10, 2, 0, 0, 0, bangkok)
	today := time.Date(2026, 3, 10, 0, 0, 0, 0, bangkok)
	source := &sourceStub{merged: []MergeRequest{
		merged(1, today, 10*time.Hour),
		merged(2, today.Add(-time.Second), 20*time.Hour),
		merged(3, today.AddDate(0, 0, -2), 40*time.Hour),
		merged(4, today.AddDate(0, 0, -2), 30*time.Hour),
		merged(5, today.AddDate(0, 0, -2).Add(-time.Second), 5*time.Hour),
		merged(6, today.AddDate(0, 0, -5), 7*time.Hour),
		merged(7, today.AddDate(0, 0, -5).Add(-time.Second), 99*time.Hour),
	}}

	report, err := NewReporter(source).Report(t.Context(), 3, now)
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if start := today.AddDate(0, 0, -5); source.gotOldest.After(start) {
		t.Errorf("Report() read merges since %v, want them since %v", source.gotOldest, start)
	}
	wantCurrent := Summary{
		Count:  4,
		Median: 25 * time.Hour,
		P75:    32*time.Hour + 30*time.Minute,
	}
	if report.Current != wantCurrent {
		t.Errorf("Report().Current = %+v, want %+v", report.Current, wantCurrent)
	}
	wantPrevious := Summary{
		Count:  2,
		Median: 6 * time.Hour,
		P75:    6*time.Hour + 30*time.Minute,
	}
	if report.Previous != wantPrevious {
		t.Errorf("Report().Previous = %+v, want %+v", report.Previous, wantPrevious)
	}
	wantDays := []Day{
		{Date: time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC), Count: 2},
		{Date: time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC), Count: 1},
		{Date: time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC), Count: 1},
	}
	if !reflect.DeepEqual(report.Days, wantDays) {
		t.Errorf("Report().Days = %v, want %v", report.Days, wantDays)
	}
	if got, want := ids(report.Slowest), []int64{3, 4, 2, 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("Report().Slowest = %v, want %v", got, want)
	}
}

// In Santiago, the clocks went from 23:59 to 01:00 in this night.
func TestReportCountsDaysWithoutAMidnight(t *testing.T) {
	santiago, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 9, 7, 12, 0, 0, 0, santiago)
	source := &sourceStub{merged: []MergeRequest{
		merged(1, time.Date(2026, 9, 5, 23, 30, 0, 0, santiago), time.Hour),
		merged(2, time.Date(2026, 9, 6, 1, 0, 0, 0, santiago), time.Hour),
	}}

	report, err := NewReporter(source).Report(t.Context(), 2, now)
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	wantDays := []Day{
		{Date: time.Date(2026, 9, 6, 0, 0, 0, 0, time.UTC), Count: 1},
		{Date: time.Date(2026, 9, 7, 0, 0, 0, 0, time.UTC)},
	}
	if !reflect.DeepEqual(report.Days, wantDays) || report.Previous.Count != 1 {
		t.Errorf("Report() = %+v, want days %v and one merge before", report, wantDays)
	}
}

func TestReportListsAtMostFiveSlowMerges(t *testing.T) {
	now := time.Date(2026, 3, 10, 15, 0, 0, 0, time.UTC)
	source := &sourceStub{}
	for id := range int64(7) {
		source.merged = append(source.merged, merged(id, now, time.Duration(id)*time.Hour))
	}

	report, err := NewReporter(source).Report(t.Context(), 7, now)
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if got, want := ids(report.Slowest), []int64{6, 5, 4, 3, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("Report().Slowest = %v, want %v", got, want)
	}
}

func TestReportFindsWhatIsOpenLongerThanMostMergesTook(t *testing.T) {
	now := time.Date(2026, 3, 10, 15, 0, 0, 0, time.UTC)
	open := func(id int64, age time.Duration, isDraft bool) MergeRequest {
		return MergeRequest{
			ID:        id,
			CreatedAt: now.Add(-age),
			IsDraft:   isDraft,
		}
	}
	opened := []MergeRequest{
		open(1, 10*time.Hour, false),
		open(2, 11*time.Hour, false),
		open(3, 50*time.Hour, false),
		open(4, 90*time.Hour, true),
	}
	tests := []struct {
		name   string
		merged []MergeRequest
		want   []int64
	}{
		{
			name: "older than three quarters of the merges, the oldest first",
			// Half of them took at most 2 hours and three quarters at most 10.
			merged: []MergeRequest{
				merged(5, now, time.Hour),
				merged(6, now, time.Hour),
				merged(7, now, 2*time.Hour),
				merged(8, now, 10*time.Hour),
				merged(9, now, 60*time.Hour),
			},
			want: []int64{3, 2},
		},
		{name: "nothing to compare with", want: []int64{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report, err := NewReporter(&sourceStub{merged: test.merged, open: opened}).Report(t.Context(), 7, now)
			if err != nil {
				t.Fatalf("Report() error = %v", err)
			}
			if got := ids(report.Aging); !reflect.DeepEqual(got, test.want) {
				t.Errorf("Report().Aging = %v, want %v", got, test.want)
			}
		})
	}
}

func TestReportOfAnEmptyPeriod(t *testing.T) {
	report, err := NewReporter(&sourceStub{}).Report(t.Context(), 7, time.Date(2026, 3, 10, 15, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if report.Current != (Summary{}) || len(report.Days) != 7 || len(report.Slowest) != 0 {
		t.Errorf("Report() = %+v, want seven days without merges", report)
	}
}

func TestReportReturnsTheErrorOfTheSource(t *testing.T) {
	broken := errors.New("broken")
	if _, err := NewReporter(&sourceStub{err: broken}).Report(t.Context(), 7, time.Now()); !errors.Is(err, broken) {
		t.Errorf("Report() error = %v, want %v", err, broken)
	}
}
