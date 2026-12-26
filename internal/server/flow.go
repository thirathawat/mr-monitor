package server

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/thirathawat/mr-monitor/internal/flow"
)

// periods are the numbers of days that a report can be about.
var periods = []int{7, 30, 90}

// flowReporter is what the route of the flow needs.
type flowReporter interface {
	Report(ctx context.Context, days int, now time.Time) (flow.Report, error)
}

type flowJSON struct {
	Current  summaryJSON            `json:"current"`
	Previous summaryJSON            `json:"previous"`
	Days     []dayJSON              `json:"days"`
	Slowest  []flowMergeRequestJSON `json:"slowest"`
	Aging    []flowMergeRequestJSON `json:"aging"`
}

// summaryJSON has null for the durations of no merges.
type summaryJSON struct {
	Count         int    `json:"count"`
	MedianSeconds *int64 `json:"medianSeconds"`
	P75Seconds    *int64 `json:"p75Seconds"`
}

type dayJSON struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type flowMergeRequestJSON struct {
	ID        string    `json:"id"`
	Reference string    `json:"reference"`
	Title     string    `json:"title"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"createdAt"`
	// TimeToMergeSeconds is null while the merge request is open.
	TimeToMergeSeconds *int64 `json:"timeToMergeSeconds"`
}

func addFlowRoute(mux *http.ServeMux, reporter flowReporter) {
	mux.Handle("GET /api/flow", handlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		days, zone, err := parsePeriod(r.URL.Query())
		if err != nil {
			return err
		}
		report, err := reporter.Report(r.Context(), days, time.Now().In(zone))
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, newFlowJSON(report))
	}))
}

// parsePeriod reads a number of days and the time zone in which they begin.
func parsePeriod(query url.Values) (days int, zone *time.Location, err error) {
	days, err = strconv.Atoi(query.Get("days"))
	if err != nil || !slices.Contains(periods, days) {
		return 0, nil, fmt.Errorf("%w: days %q", errRequestInvalid, query.Get("days"))
	}
	// LoadLocation takes no name for UTC.
	name := query.Get("timeZone")
	if name == "" {
		return 0, nil, fmt.Errorf("%w: no time zone", errRequestInvalid)
	}
	zone, err = time.LoadLocation(name)
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %w", errRequestInvalid, err)
	}
	return days, zone, nil
}

func newFlowJSON(report flow.Report) flowJSON {
	days := make([]dayJSON, 0, len(report.Days))
	for _, day := range report.Days {
		days = append(days, dayJSON{
			Date:  day.Date.Format(time.DateOnly),
			Count: day.Count,
		})
	}
	return flowJSON{
		Current:  newSummaryJSON(report.Current),
		Previous: newSummaryJSON(report.Previous),
		Days:     days,
		Slowest:  newFlowMergeRequestsJSON(report.Slowest),
		Aging:    newFlowMergeRequestsJSON(report.Aging),
	}
}

func newSummaryJSON(summary flow.Summary) summaryJSON {
	if summary.Count == 0 {
		return summaryJSON{}
	}
	return summaryJSON{
		Count:         summary.Count,
		MedianSeconds: toSeconds(summary.Median),
		P75Seconds:    toSeconds(summary.P75),
	}
}

func newFlowMergeRequestsJSON(mergeRequests []flow.MergeRequest) []flowMergeRequestJSON {
	list := make([]flowMergeRequestJSON, 0, len(mergeRequests))
	for _, mergeRequest := range mergeRequests {
		item := flowMergeRequestJSON{
			ID:        strconv.FormatInt(mergeRequest.ID, 10),
			Reference: fmt.Sprintf("%s!%d", mergeRequest.Project, mergeRequest.IID),
			Title:     mergeRequest.Title,
			URL:       mergeRequest.URL,
			CreatedAt: mergeRequest.CreatedAt,
		}
		if !mergeRequest.MergedAt.IsZero() {
			item.TimeToMergeSeconds = toSeconds(mergeRequest.TimeToMerge())
		}
		list = append(list, item)
	}
	return list
}

func toSeconds(duration time.Duration) *int64 {
	return new(int64(duration.Seconds()))
}
