package gitlab

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/thirathawat/mr-monitor/internal/delivery"
)

func TestFetchChangesReadsTheCommitsOfEveryPage(t *testing.T) {
	client := newTestClient(t, func(asked question) string {
		if asked.Variables["after"] == nil {
			return `{"data":{"currentUser":{"mergeRequests":{"pageInfo":{"hasNextPage":true,"endCursor":"p1"},"nodes":[
				{"id":"gid://gitlab/MergeRequest/1","project":{"fullPath":"shop/api"},"commits":{"pageInfo":{"hasNextPage":true},"nodes":[
					{"authorEmail":"mint@example.com","authoredDate":"2026-03-01T16:00:00+07:00","committedDate":"2026-03-02T09:00:00Z"}]}}]}}}}`
		}
		return `{"data":{"currentUser":{"mergeRequests":{` + lastPage + `,"nodes":[
			{"id":"gid://gitlab/MergeRequest/2","project":{"fullPath":"shop/web"},"commits":{"nodes":[]}}]}}}}`
	})

	got, err := client.FetchChanges(t.Context())
	if err != nil {
		t.Fatalf("FetchChanges() error = %v", err)
	}

	if len(got) != 2 || got[0].MergeRequestID != 1 || got[0].Project != "shop/api" || got[1].MergeRequestID != 2 || len(got[0].Commits) != 1 {
		t.Fatalf("FetchChanges() = %+v, want merge requests 1 and 2 with one commit", got)
	}
	if !got[0].HasMoreCommits || got[1].HasMoreCommits {
		t.Errorf("HasMoreCommits = %t and %t, want it only for the first", got[0].HasMoreCommits, got[1].HasMoreCommits)
	}
	commit := got[0].Commits[0]
	if commit.AuthorEmail != "mint@example.com" ||
		!commit.AuthoredAt.Equal(time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)) ||
		!commit.CommittedAt.Equal(time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)) {
		t.Errorf("commit = %+v, want the author and both times of the answer", commit)
	}
}

func TestFetchChangesRefusesATokenThatBelongsToNobody(t *testing.T) {
	client := newTestClient(t, func(question) string { return `{"data":{"currentUser":null}}` })

	if _, err := client.FetchChanges(t.Context()); !errors.Is(err, ErrTokenRejected) {
		t.Errorf("FetchChanges() error = %v, want %v", err, ErrTokenRejected)
	}
}

// newBranchClient returns a client of a GitLab with a branch of 150 commits and
// one without any.
func newBranchClient(t *testing.T) (client *Client, readPages func() []string) {
	t.Helper()
	write := func(w http.ResponseWriter, body string) {
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write the answer: %v", err)
		}
	}
	var pages []string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v4/projects/shop%2Fapi/repository/branches/release%2Fquiet", func(w http.ResponseWriter, _ *http.Request) {
		write(w, "{}")
	})
	mux.HandleFunc("GET /api/v4/projects/shop%2Fapi/repository/commits", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.Header.Get("Authorization") != "Bearer made-up" || query.Get("since") != "2026-03-01T09:00:00Z" {
			t.Errorf("request = %s, want an authorized question for the commits since the time", r.URL)
		}
		if query.Get("ref_name") != "release/beta" {
			// GitLab answers the same for a branch that does not exist.
			write(w, "[]")
			return
		}
		pages = append(pages, query.Get("page"))
		size := map[string]int{"1": 100, "2": 50}[query.Get("page")]
		commit := `{"author_email":"mint@example.com","authored_date":"2026-03-01T09:00:00.000Z","committed_date":"2026-03-02T09:00:00.000Z"}`
		write(w, "["+strings.Join(slices.Repeat([]string{commit}, size), ",")+"]")
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return NewClient(server.URL, "made-up"), func() []string { return pages }
}

var since = time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)

func TestBranchCommitsReadsEveryPage(t *testing.T) {
	client, readPages := newBranchClient(t)
	want := delivery.Commit{
		AuthorEmail: "mint@example.com",
		AuthoredAt:  since,
		CommittedAt: since.AddDate(0, 0, 1),
	}

	count := 0
	for commit, err := range client.BranchCommits(t.Context(), "shop/api", "release/beta", since) {
		if err != nil || commit != want {
			t.Fatalf("commit = %+v, %v, want %+v", commit, err, want)
		}
		count++
	}

	if pages := readPages(); count != 150 || !reflect.DeepEqual(pages, []string{"1", "2"}) {
		t.Errorf("read %d commits from pages %v, want 150 from 2 pages", count, pages)
	}
}

func TestBranchCommitsReadsNoMoreThanIsAskedFor(t *testing.T) {
	client, readPages := newBranchClient(t)

	for _, err := range client.BranchCommits(t.Context(), "shop/api", "release/beta", since) {
		if err != nil {
			t.Fatalf("BranchCommits() error = %v", err)
		}
		break
	}

	if pages := readPages(); len(pages) != 1 {
		t.Errorf("read the pages %v, want only the first one", pages)
	}
}

// In a public project, the code can be for its members only.
func TestBranchCommitsTreatsHiddenCodeAsNoBranch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(server.Close)

	var got error
	for _, err := range NewClient(server.URL, "made-up").BranchCommits(t.Context(), "shop/api", "beta", since) {
		got = err
	}

	if !errors.Is(got, delivery.ErrBranchNotFound) {
		t.Errorf("BranchCommits() error = %v, want %v", got, delivery.ErrBranchNotFound)
	}
}

func TestBranchCommitsTellsAMissingBranchFromAQuietOne(t *testing.T) {
	client, _ := newBranchClient(t)
	for branch, want := range map[string]error{"gone": delivery.ErrBranchNotFound, "release/quiet": nil} {
		var got error
		for _, err := range client.BranchCommits(t.Context(), "shop/api", branch, since) {
			got = err
		}

		if !errors.Is(got, want) {
			t.Errorf("BranchCommits() of %s error = %v, want %v", branch, got, want)
		}
	}
}
