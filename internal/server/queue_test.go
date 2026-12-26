package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/thirathawat/mr-monitor/internal/gitlab"
	"github.com/thirathawat/mr-monitor/internal/review"
)

// deskStub answers with what a test prepared and notes every change.
type deskStub struct {
	queue   review.Queue
	err     error
	changes []string
}

func (d *deskStub) Load(context.Context) (review.Queue, error) { return d.queue, d.err }

func (d *deskStub) note(format string, values ...any) error {
	d.changes = append(d.changes, fmt.Sprintf(format, values...))
	return d.err
}

func (d *deskStub) Snooze(_ context.Context, id int64, revision string) error {
	return d.note("snooze %d %s", id, revision)
}

func (d *deskStub) Wake(_ context.Context, id int64) error { return d.note("wake %d", id) }

func (d *deskStub) MarkSelfReviewed(_ context.Context, id int64, headSHA string) error {
	return d.note("self-reviewed %d %s", id, headSHA)
}

func (d *deskStub) UnmarkSelfReviewed(_ context.Context, id int64) error {
	return d.note("not self-reviewed %d", id)
}

func (d *deskStub) Follow(_ context.Context, link string) error { return d.note("follow %s", link) }

func (d *deskStub) Unfollow(_ context.Context, id int64) error { return d.note("unfollow %d", id) }

// readSample returns the JSON of a file that the specs of the client read too.
func readSample(t *testing.T, name string) any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return parseJSON(t, data)
}

func parseJSON(t *testing.T, data []byte) any {
	t.Helper()
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("parse %s: %v", data, err)
	}
	return value
}

func TestQueueAnswersWithEveryGroup(t *testing.T) {
	handler := New(Config{Desk: &deskStub{queue: review.Queue{
		Yours: []review.Item{{
			MergeRequest: review.MergeRequest{
				ID:        42,
				Project:   "shop/api",
				IID:       7,
				Title:     "Add export",
				URL:       "https://git.example.com/shop/api/-/merge_requests/7",
				Author:    "ton",
				State:     review.StateOpen,
				HeadSHA:   "abc42",
				CreatedAt: time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC),
			},
			Role:     review.RoleReviewer,
			Step:     review.StepReview,
			Revision: "r42",
		}},
		Waiting: []review.Item{{
			MergeRequest: review.MergeRequest{
				ID:        43,
				Project:   "shop/web",
				IID:       8,
				Title:     "Cache lookups",
				URL:       "https://git.example.com/shop/web/-/merge_requests/8",
				Author:    "mint",
				State:     review.StateOpen,
				HeadSHA:   "abc43",
				CreatedAt: time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC),
			},
			Base:           &review.MergeRequest{IID: 7},
			Role:           review.RoleAuthor,
			Step:           review.StepAwaitPipeline,
			Revision:       "r43",
			IsSelfReviewed: true,
		}},
		Finished: []review.Item{{
			MergeRequest: review.MergeRequest{
				ID:        44,
				Project:   "shop/web",
				IID:       9,
				Title:     "Try maps",
				URL:       "https://git.example.com/shop/web/-/merge_requests/9",
				Author:    "fah",
				State:     review.StateMerged,
				HeadSHA:   "abc44",
				CreatedAt: time.Date(2026, 3, 3, 9, 0, 0, 0, time.UTC),
			},
			Role:       review.RoleFollower,
			Step:       review.StepAwaitOthers,
			Revision:   "r44",
			IsFollowed: true,
		}},
	}}})

	response := send(handler, newRequest(http.MethodGet, "/api/queue"))

	if response.Code != http.StatusOK {
		t.Errorf("GET /api/queue = %d, want 200", response.Code)
	}
	if got, want := parseJSON(t, response.Body.Bytes()), readSample(t, "responses/queue.json"); !reflect.DeepEqual(got, want) {
		t.Errorf("GET /api/queue = %v, want %v", got, want)
	}
}

func TestQueueSaysWhyGitLabDidNotAnswer(t *testing.T) {
	tests := []struct {
		err        error
		wantStatus int
		wantCode   string
	}{
		{err: gitlab.ErrTokenRejected, wantStatus: http.StatusBadGateway, wantCode: "GITLAB_TOKEN_REJECTED"},
		{err: gitlab.ErrAccessDenied, wantStatus: http.StatusBadGateway, wantCode: "GITLAB_ACCESS_DENIED"},
		{err: gitlab.ErrUnavailable, wantStatus: http.StatusBadGateway, wantCode: "GITLAB_UNAVAILABLE"},
		{err: gitlab.ErrQueryRefused, wantStatus: http.StatusBadGateway, wantCode: "GITLAB_QUERY_REFUSED"},
		{err: errors.New("secret detail"), wantStatus: http.StatusInternalServerError, wantCode: "UNEXPECTED"},
	}
	for _, test := range tests {
		t.Run(test.wantCode, func(t *testing.T) {
			handler := New(Config{Desk: &deskStub{err: fmt.Errorf("read: %w", test.err)}})

			response := send(handler, newRequest(http.MethodGet, "/api/queue"))

			want := `{"error":{"code":"` + test.wantCode + `"}}`
			if response.Code != test.wantStatus || response.Body.String() != want {
				t.Errorf("GET /api/queue = %d %s, want %d %s", response.Code, response.Body, test.wantStatus, want)
			}
		})
	}
}

func TestRefusalCodesMatchTheSharedList(t *testing.T) {
	codes := []any{}
	for _, refusal := range refusals {
		codes = append(codes, refusal.code)
	}
	codes = append(codes, "UNEXPECTED")
	if want := readSample(t, "refusal-codes.json"); !reflect.DeepEqual(codes, want) {
		t.Errorf("refusal codes = %v, want %v", codes, want)
	}
}

// constantsOf reads the values of the constants of a type from its source, so that
// a new one cannot be forgotten here.
func constantsOf(t *testing.T, path, typeName string) []any {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var values []any
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		if name, ok := spec.Type.(*ast.Ident); !ok || name.Name != typeName {
			return true
		}
		for _, value := range spec.Values {
			if literal, ok := value.(*ast.BasicLit); ok {
				values = append(values, strings.Trim(literal.Value, `"`))
			}
		}
		return true
	})
	return values
}

func TestWordsMatchTheSharedLists(t *testing.T) {
	// JSON knows only floats.
	var offered []any
	for _, days := range periods {
		offered = append(offered, float64(days))
	}
	got := map[string]any{
		"roles":        constantsOf(t, "../review/step.go", "Role"),
		"states":       constantsOf(t, "../review/merge_request.go", "State"),
		"steps":        constantsOf(t, "../review/step.go", "Step"),
		"branchStates": constantsOf(t, "../delivery/report.go", "State"),
		"periods":      offered,
	}
	if want := readSample(t, "words.json"); !reflect.DeepEqual(any(got), want) {
		t.Errorf("words = %v, want %v", got, want)
	}
}
