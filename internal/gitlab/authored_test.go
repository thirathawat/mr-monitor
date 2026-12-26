package gitlab

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/thirathawat/mr-monitor/internal/flow"
)

func TestFetchMergedReadsEveryPage(t *testing.T) {
	client := newTestClient(t, func(asked question) string {
		if !strings.Contains(asked.Query, `authoredMergeRequests(state: merged, mergedAfter: "2026-03-01T09:00:00Z",`) {
			t.Errorf("question = %s, want the merged ones since the time", asked.Query)
		}
		if asked.Variables["after"] == nil {
			return `{"data":{"currentUser":{"mergeRequests":{"pageInfo":{"hasNextPage":true,"endCursor":"p1"},"nodes":[
				{"id":"gid://gitlab/MergeRequest/1","iid":"7","title":"Add export","webUrl":"https://git.example.com/shop/api/-/merge_requests/7",
				 "draft":false,"createdAt":"2026-03-01T16:00:00+07:00","mergedAt":"2026-03-02T09:00:00Z","project":{"fullPath":"shop/api"}}]}}}}`
		}
		return `{"data":{"currentUser":{"mergeRequests":{` + lastPage + `,"nodes":[
			{"id":"gid://gitlab/MergeRequest/2","iid":"8","createdAt":"2026-03-01T09:00:00Z","mergedAt":"2026-03-02T09:00:00Z"}]}}}}`
	})

	got, err := client.FetchMerged(t.Context(), since)
	if err != nil {
		t.Fatalf("FetchMerged() error = %v", err)
	}

	if len(got) != 2 || got[1].ID != 2 {
		t.Fatalf("FetchMerged() = %+v, want merge requests 1 and 2", got)
	}
	got[0].CreatedAt = got[0].CreatedAt.UTC()
	want := flow.MergeRequest{
		ID:        1,
		Project:   "shop/api",
		IID:       7,
		Title:     "Add export",
		URL:       "https://git.example.com/shop/api/-/merge_requests/7",
		CreatedAt: since,
		MergedAt:  since.AddDate(0, 0, 1),
	}
	if !reflect.DeepEqual(got[0], want) {
		t.Errorf("FetchMerged()[0] = %+v, want %+v", got[0], want)
	}
}

func TestFetchUnmergedReadsTheOpenOnes(t *testing.T) {
	client := newTestClient(t, func(asked question) string {
		if !strings.Contains(asked.Query, "authoredMergeRequests(state: opened,") {
			t.Errorf("question = %s, want the open ones", asked.Query)
		}
		return `{"data":{"currentUser":{"mergeRequests":{` + lastPage + `,"nodes":[
			{"id":"gid://gitlab/MergeRequest/3","iid":"9","draft":true,"createdAt":"2026-03-01T09:00:00Z","mergedAt":null}]}}}}`
	})

	got, err := client.FetchUnmerged(t.Context())
	if err != nil {
		t.Fatalf("FetchUnmerged() error = %v", err)
	}

	want := []flow.MergeRequest{{
		ID:        3,
		IID:       9,
		IsDraft:   true,
		CreatedAt: time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC),
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FetchUnmerged() = %+v, want %+v", got, want)
	}
}

func TestFetchUnmergedRefusesATokenThatBelongsToNobody(t *testing.T) {
	client := newTestClient(t, func(question) string { return `{"data":{"currentUser":null}}` })

	if _, err := client.FetchUnmerged(t.Context()); !errors.Is(err, ErrTokenRejected) {
		t.Errorf("FetchUnmerged() error = %v, want %v", err, ErrTokenRejected)
	}
}
