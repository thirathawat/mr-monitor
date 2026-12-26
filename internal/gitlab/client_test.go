package gitlab

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/thirathawat/mr-monitor/internal/review"
)

// question is a GraphQL request as the server under test receives it.
type question struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

// newTestClient returns a client of a GitLab that answers each question with the
// JSON that answer returns.
func newTestClient(t *testing.T, answer func(question) string) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var asked question
		if err := json.NewDecoder(r.Body).Decode(&asked); err != nil {
			t.Errorf("decode the question: %v", err)
		}
		if r.Method != http.MethodPost || r.URL.Path != "/gitlab/api/graphql" || r.Header.Get("Authorization") != "Bearer made-up" {
			t.Errorf("request = %s %s with authorization %q, want an authorized POST /gitlab/api/graphql", r.Method, r.URL.Path, r.Header.Get("Authorization"))
		}
		if _, err := w.Write([]byte(answer(asked))); err != nil {
			t.Errorf("write the answer: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	return NewClient(server.URL+"/gitlab", "made-up")
}

const lastPage = `"pageInfo":{"hasNextPage":false,"endCursor":null}`

const fullMergeRequest = `{
	"id":"gid://gitlab/MergeRequest/42","iid":"7","title":"Add export","webUrl":"https://git.example.com/shop/api/-/merge_requests/7",
	"state":"opened","draft":true,"conflicts":true,
	"createdAt":"2026-03-01T09:00:00Z","updatedAt":"2026-03-02T09:00:00Z",
	"sourceBranch":"export","targetBranch":"main","sourceProjectId":2,"targetProjectId":1,"diffHeadSha":"abc",
	"detailedMergeStatus":"NOT_APPROVED","headPipeline":{"status":"RUNNING"},
	"project":{"fullPath":"shop/api"},"author":{"username":"mint"},
	"reviewers":{"nodes":[{"username":"ton","mergeRequestInteraction":{"reviewState":"REQUESTED_CHANGES"}}]},
	"approvedBy":{"nodes":[{"username":"fah"}]},
	"resolvableDiscussionsCount":3,"resolvedDiscussionsCount":2}`

func TestFetchOpenReadsEveryPageAndTheOpenThreads(t *testing.T) {
	small := func(id string) string {
		return `{"id":"gid://gitlab/MergeRequest/` + id + `","iid":"1","state":"opened","author":{"username":"mint"},"project":{"fullPath":"shop/web"}}`
	}
	note := func(author, isSystem string) string {
		return `{"system":` + isSystem + `,"author":{"username":"` + author + `"}}`
	}
	thread := func(resolvable, resolved, first, last string) string {
		return `{"resolvable":` + resolvable + `,"resolved":` + resolved + `,"first":{"nodes":[` + first + `]},"last":{"nodes":[` + last + `]}}`
	}
	comment := note("x", "false")
	client := newTestClient(t, func(asked question) string {
		after := asked.Variables["after"]
		switch {
		case strings.Contains(asked.Query, "discussions(") && after == nil:
			if asked.Variables["id"] != "gid://gitlab/MergeRequest/42" {
				t.Errorf("threads asked for %v, want only the merge request with open ones", asked.Variables["id"])
			}
			return `{"data":{"mergeRequest":{"discussions":{"pageInfo":{"hasNextPage":true,"endCursor":"t1"},"nodes":[` +
				thread("false", "false", comment, comment) + `,` + thread("true", "true", comment, comment) + `]}}}}`
		case strings.Contains(asked.Query, "discussions("):
			return `{"data":{"mergeRequest":{"discussions":{` + lastPage + `,"nodes":[` +
				thread("true", "false", note("ton", "false"), note("ton", "false")+`,`+note("mint", "false")) + `,` +
				// A push adds notes to a thread, which answer nothing.
				thread("true", "false", note("ton", "false"), note("fah", "false")+`,`+note("mint", "true")) + `,` +
				thread("true", "false", note("ton", "false"), note("mint", "true")) + `]}}}}`
		case strings.Contains(asked.Query, "authoredMergeRequests") && after == nil:
			return `{"data":{"currentUser":{"username":"mint","mergeRequests":{"pageInfo":{"hasNextPage":true,"endCursor":"p1"},"nodes":[` + fullMergeRequest + `]}}}}`
		case strings.Contains(asked.Query, "authoredMergeRequests"):
			if after != "p1" {
				t.Errorf("second page asked after %v, want p1", after)
			}
			return `{"data":{"currentUser":{"username":"mint","mergeRequests":{` + lastPage + `,"nodes":[` + small("43") + `]}}}}`
		default:
			return `{"data":{"currentUser":{"username":"mint","mergeRequests":{` + lastPage + `,"nodes":[` + small("44") + `]}}}}`
		}
	})

	got, err := client.FetchOpen(t.Context())
	if err != nil {
		t.Fatalf("FetchOpen() error = %v", err)
	}

	bare := func(id int64) review.MergeRequest {
		return review.MergeRequest{ID: id, Project: "shop/web", IID: 1, Author: "mint", State: review.StateOpen}
	}
	want := review.Open{
		Viewer: "mint",
		Authored: []review.MergeRequest{
			{
				ID:            42,
				Project:       "shop/api",
				IID:           7,
				Title:         "Add export",
				URL:           "https://git.example.com/shop/api/-/merge_requests/7",
				Author:        "mint",
				State:         review.StateOpen,
				IsDraft:       true,
				HasConflicts:  true,
				CreatedAt:     time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC),
				UpdatedAt:     time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC),
				HeadSHA:       "abc",
				SourceBranch:  "export",
				TargetBranch:  "main",
				IsFromFork:    true,
				MergeStatus:   review.MergeStatusNeedsApproval,
				Pipeline:      review.PipelineRunning,
				Reviewers:     []review.Reviewer{{Username: "ton", Verdict: review.VerdictChangesRequested}},
				ApprovalCount: 1,
				OpenThreads: []review.Thread{
					{StartedBy: "ton", LastReplyBy: "mint"},
					{StartedBy: "ton", LastReplyBy: "fah"},
					{StartedBy: "ton", LastReplyBy: "ton"},
				},
			},
			bare(43),
		},
		ReviewRequested: []review.MergeRequest{bare(44)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FetchOpen() =\n%+v\nwant\n%+v", got, want)
	}
}

func TestToMergeRequestReadsTheWordsOfGitLab(t *testing.T) {
	statuses := map[string]review.MergeStatus{
		"MERGEABLE":                review.MergeStatusReady,
		"UNCHECKED":                review.MergeStatusChecking,
		"CHECKING":                 review.MergeStatusChecking,
		"PREPARING":                review.MergeStatusChecking,
		"APPROVALS_SYNCING":        review.MergeStatusChecking,
		"CONFLICT":                 review.MergeStatusConflicts,
		"NEED_REBASE":              review.MergeStatusNeedsRebase,
		"CI_MUST_PASS":             review.MergeStatusNeedsPipeline,
		"CI_STILL_RUNNING":         review.MergeStatusPipelineRunning,
		"NOT_APPROVED":             review.MergeStatusNeedsApproval,
		"REQUESTED_CHANGES":        review.MergeStatusChangesRequested,
		"DISCUSSIONS_NOT_RESOLVED": review.MergeStatusUnknown,
		"LOCKED_PATHS":             review.MergeStatusUnknown,
		"NEWER_THAN_THIS_APP":      review.MergeStatusUnknown,
	}
	for word, want := range statuses {
		node := mergeRequestNode{ID: "gid://gitlab/MergeRequest/1", IID: "1", MergeStatus: word}
		if got, err := node.toMergeRequest(); err != nil || got.MergeStatus != want {
			t.Errorf("toMergeRequest() of status %s = %v, %v, want %v", word, got.MergeStatus, err, want)
		}
	}
	pipelines := map[string]review.Pipeline{
		"FAILED":               review.PipelineFailed,
		"CREATED":              review.PipelineRunning,
		"WAITING_FOR_RESOURCE": review.PipelineRunning,
		"WAITING_FOR_CALLBACK": review.PipelineRunning,
		"PREPARING":            review.PipelineRunning,
		"PENDING":              review.PipelineRunning,
		"RUNNING":              review.PipelineRunning,
		"CANCELING":            review.PipelineRunning,
		"SCHEDULED":            review.PipelineRunning,
		"SUCCESS":              review.PipelineOther,
		"MANUAL":               review.PipelineManual,
		"CANCELED":             review.PipelineOther,
	}
	for word, want := range pipelines {
		node := mergeRequestNode{ID: "gid://gitlab/MergeRequest/1", IID: "1", HeadPipeline: &pipelineNode{Status: word}}
		if got, err := node.toMergeRequest(); err != nil || got.Pipeline != want {
			t.Errorf("toMergeRequest() of pipeline %s = %v, %v, want %v", word, got.Pipeline, err, want)
		}
	}
	verdicts := map[string]review.Verdict{
		"UNREVIEWED":        review.VerdictPending,
		"REVIEW_STARTED":    review.VerdictPending,
		"UNAPPROVED":        review.VerdictPending,
		"REVIEWED":          review.VerdictCommented,
		"REQUESTED_CHANGES": review.VerdictChangesRequested,
		"APPROVED":          review.VerdictApproved,
	}
	for word, want := range verdicts {
		if got := (reviewerNode{Interaction: &interactionNode{ReviewState: word}}).toReviewer().Verdict; got != want {
			t.Errorf("toReviewer() of state %s = %v, want %v", word, got, want)
		}
	}
}

func TestFetchOpenTellsWhyGitLabDidNotAnswer(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{name: "expired token", status: http.StatusUnauthorized, body: `{"errors":[{"message":"Invalid token"}]}`, want: ErrTokenRejected},
		{name: "token that belongs to nobody", status: http.StatusOK, body: `{"data":{"currentUser":null}}`, want: ErrTokenRejected},
		{name: "token without the scope", status: http.StatusForbidden, body: `{"error":"insufficient_scope"}`, want: ErrAccessDenied},
		{name: "GitLab is down", status: http.StatusBadGateway, body: `<html>`, want: ErrUnavailable},
		{name: "too many requests", status: http.StatusTooManyRequests, body: `Retry later`, want: ErrUnavailable},
		{name: "a page instead of an answer", status: http.StatusOK, body: `<html>`, want: ErrUnavailable},
		{name: "a field that this GitLab lacks", status: http.StatusOK, body: `{"errors":[{"message":"Field 'x' doesn't exist"}]}`, want: ErrQueryRefused},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(test.status)
				if _, err := w.Write([]byte(test.body)); err != nil {
					t.Errorf("write the answer: %v", err)
				}
			}))
			defer server.Close()

			if _, err := NewClient(server.URL, "made-up").FetchOpen(t.Context()); !errors.Is(err, test.want) {
				t.Errorf("FetchOpen() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestFetchOpenTellsThatNobodyListens(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	if _, err := NewClient(server.URL, "made-up").FetchOpen(t.Context()); !errors.Is(err, ErrUnavailable) {
		t.Errorf("FetchOpen() error = %v, want %v", err, ErrUnavailable)
	}
}

// A redirect could carry the token to another site.
func TestClientFollowsNoRedirect(t *testing.T) {
	wasFollowed := false
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { wasFollowed = true }))
	defer target.Close()
	server := httptest.NewServer(http.RedirectHandler(target.URL, http.StatusTemporaryRedirect))
	defer server.Close()

	_, err := NewClient(server.URL, "made-up").FetchOpen(t.Context())

	if !errors.Is(err, ErrUnavailable) || wasFollowed {
		t.Errorf("FetchOpen() error = %v, followed = %t, want %v and no redirect", err, wasFollowed, ErrUnavailable)
	}
}

func TestFetchByIDReadsInPartsAndSkipsDeletedOnes(t *testing.T) {
	var sizes []int
	client := newTestClient(t, func(asked question) string {
		sizes = append(sizes, len(asked.Variables))
		if len(asked.Variables) == 1 {
			return `{"data":{"m0":null}}`
		}
		return `{"data":{
			"m0":{"id":"gid://gitlab/MergeRequest/1","iid":"1","state":"merged"},
			"m1":null,
			"m2":{"id":"` + asked.Variables["id2"].(string) + `","iid":"3","state":"closed"}}}`
	})

	got, err := client.FetchByID(t.Context(), []int64{1, 2, 3, 4, 5, 6})
	if err != nil {
		t.Fatalf("FetchByID() error = %v", err)
	}

	want := []review.MergeRequest{{ID: 1, IID: 1, State: review.StateMerged}, {ID: 3, IID: 3, State: review.StateClosed}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FetchByID() = %+v, want %+v", got, want)
	}
	if want := []int{5, 1}; !reflect.DeepEqual(sizes, want) {
		t.Errorf("asked for %v merge requests at a time, want %v", sizes, want)
	}
}

func TestFindIDReadsLinksAsPeopleCopyThem(t *testing.T) {
	client := newTestClient(t, func(asked question) string {
		if asked.Variables["project"] == "shop/tools/api" && asked.Variables["iid"] == "7" {
			return `{"data":{"project":{"mergeRequest":{"id":"gid://gitlab/MergeRequest/42"}}}}`
		}
		if asked.Variables["project"] == "shop/tools/api" {
			return `{"data":{"project":{"mergeRequest":null}}}`
		}
		return `{"data":{"project":null}}`
	})
	page := client.baseURL + "/shop/tools/api/-/merge_requests/7"
	tests := []struct {
		name    string
		link    string
		want    int64
		wantErr error
	}{
		{name: "page", link: page, want: 42},
		{name: "spaces around", link: " " + page + "\n", want: 42},
		{name: "tab of the page", link: page + "/diffs?view=inline#note_1", want: 42},
		{name: "slash at the end", link: page + "/", want: 42},
		{name: "unknown number", link: client.baseURL + "/shop/tools/api/-/merge_requests/8", wantErr: review.ErrNotFound},
		{name: "unknown project", link: client.baseURL + "/shop/other/-/merge_requests/7", wantErr: review.ErrNotFound},
		{name: "another GitLab", link: "https://git.example.org/gitlab/shop/tools/api/-/merge_requests/7", wantErr: review.ErrLinkInvalid},
		{name: "an issue", link: client.baseURL + "/shop/tools/api/-/issues/7", wantErr: review.ErrLinkInvalid},
		{name: "a list", link: client.baseURL + "/shop/tools/api/-/merge_requests", wantErr: review.ErrLinkInvalid},
		{name: "no number", link: client.baseURL + "/shop/tools/api/-/merge_requests/new", wantErr: review.ErrLinkInvalid},
		{name: "no project", link: client.baseURL + "/-/merge_requests/7", wantErr: review.ErrLinkInvalid},
		{name: "nothing", link: "", wantErr: review.ErrLinkInvalid},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := client.FindID(t.Context(), test.link)
			if got != test.want || !errors.Is(err, test.wantErr) {
				t.Errorf("FindID(%q) = %d, %v, want %d, %v", test.link, got, err, test.want, test.wantErr)
			}
		})
	}
}

// The made-up answers of the other tests hold fields that nobody asked for.
func TestQuestionsAskForWhatIsRead(t *testing.T) {
	tests := []struct {
		fields string
		node   reflect.Type
	}{
		{fields: mergeRequestFields, node: reflect.TypeFor[mergeRequestNode]()},
		{fields: noteFields, node: reflect.TypeFor[noteNode]()},
		{fields: changeFields, node: reflect.TypeFor[changeNode]()},
		{fields: changeFields, node: reflect.TypeFor[commitNode]()},
		{fields: authoredFields, node: reflect.TypeFor[authoredNode]()},
	}
	for _, test := range tests {
		for i := range test.node.NumField() {
			name := test.node.Field(i).Tag.Get("json")
			if !regexp.MustCompile(`\b` + name + `\b`).MatchString(test.fields) {
				t.Errorf("the question for a %s lacks %s", test.node.Name(), name)
			}
		}
	}
	// Those that only merge another branch are on no other one.
	if !strings.Contains(changeFields, "commits: commitsWithoutMergeCommits(") {
		t.Error("the question for the commits does not leave merges out")
	}
}
