package server

import (
	"context"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/thirathawat/mr-monitor/internal/flow"
)

type flowStub struct {
	report  flow.Report
	gotDays int
	gotNow  time.Time
}

func (s *flowStub) Report(_ context.Context, days int, now time.Time) (flow.Report, error) {
	s.gotDays, s.gotNow = days, now
	return s.report, nil
}

func TestFlowAnswersWithTheReport(t *testing.T) {
	reporter := &flowStub{report: flow.Report{
		Current: flow.Summary{
			Count:  3,
			Median: 25 * time.Hour,
			P75:    50 * time.Hour,
		},
		Days: []flow.Day{
			{Date: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)},
			{
				Date:  time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC),
				Count: 3,
			},
		},
		Slowest: []flow.MergeRequest{{
			ID:        42,
			Project:   "shop/api",
			IID:       7,
			Title:     "Add export",
			URL:       "https://git.example.com/shop/api/-/merge_requests/7",
			CreatedAt: time.Date(2026, 2, 28, 9, 0, 0, 0, time.UTC),
			MergedAt:  time.Date(2026, 3, 2, 11, 0, 0, 0, time.UTC),
		}},
		Aging: []flow.MergeRequest{{
			ID:        43,
			Project:   "shop/web",
			IID:       8,
			Title:     "Try maps",
			URL:       "https://git.example.com/shop/web/-/merge_requests/8",
			CreatedAt: time.Date(2026, 2, 1, 9, 0, 0, 0, time.UTC),
		}},
	}}

	handler := New(Config{
		Desk: &deskStub{},
		Flow: reporter,
	})

	response := send(handler, newRequest(http.MethodGet, "/api/flow?days=30&timeZone=Asia/Bangkok"))

	if got, want := parseJSON(t, response.Body.Bytes()), readSample(t, "responses/flow.json"); response.Code != http.StatusOK || !reflect.DeepEqual(got, want) {
		t.Errorf("GET /api/flow = %d %v, want 200 %v", response.Code, got, want)
	}
	if reporter.gotDays != 30 || reporter.gotNow.Location().String() != "Asia/Bangkok" || time.Since(reporter.gotNow) > time.Minute {
		t.Errorf("Report() got %d days and %v, want 30 days until now in Bangkok", reporter.gotDays, reporter.gotNow)
	}
}

func TestFlowRefusesWhatItCannotRead(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{name: "nothing"},
		{name: "days that are not a number", query: "?days=many&timeZone=UTC"},
		{name: "a period that is not offered", query: "?days=31&timeZone=UTC"},
		{name: "no time zone", query: "?days=30"},
		{name: "a time zone that does not exist", query: "?days=30&timeZone=Moon/Base"},
	}
	handler := New(Config{
		Desk: &deskStub{},
		Flow: &flowStub{},
	})
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := send(handler, newRequest(http.MethodGet, "/api/flow"+test.query))

			if response.Code != http.StatusBadRequest {
				t.Errorf("GET /api/flow%s = %d, want %d", test.query, response.Code, http.StatusBadRequest)
			}
		})
	}
}
