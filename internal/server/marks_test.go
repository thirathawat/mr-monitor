package server

import (
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/thirathawat/mr-monitor/internal/review"
)

func newRequestWithBody(method, path, body string) *http.Request {
	r := newRequest(method, path)
	r.Body = io.NopCloser(strings.NewReader(body))
	return r
}

func TestMarksReachTheDesk(t *testing.T) {
	tests := []struct {
		method string
		path   string
		body   string
		want   string
	}{
		{method: http.MethodPut, path: "/api/snoozes/42", body: `{"revision":"r1"}`, want: "snooze 42 r1"},
		{method: http.MethodDelete, path: "/api/snoozes/42", want: "wake 42"},
		{method: http.MethodPut, path: "/api/self-reviews/42", body: `{"headSha":"abc"}`, want: "self-reviewed 42 abc"},
		{method: http.MethodDelete, path: "/api/self-reviews/42", want: "not self-reviewed 42"},
		{method: http.MethodPost, path: "/api/follows", body: `{"link":"https://git.example.com/a/b/-/merge_requests/1"}`, want: "follow https://git.example.com/a/b/-/merge_requests/1"},
		{method: http.MethodDelete, path: "/api/follows/42", want: "unfollow 42"},
	}
	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			desk := &deskStub{}

			response := send(New(Config{Desk: desk}), newRequestWithBody(test.method, test.path, test.body))

			if response.Code != http.StatusNoContent || response.Body.Len() > 0 {
				t.Errorf("response = %d %q, want 204 without a body", response.Code, response.Body)
			}
			if want := []string{test.want}; !reflect.DeepEqual(desk.changes, want) {
				t.Errorf("changes = %q, want %q", desk.changes, want)
			}
		})
	}
}

func TestMarksRefuseUnusableRequests(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "snooze of something without a number", method: http.MethodPut, path: "/api/snoozes/x", body: `{"revision":"r1"}`},
		{name: "snooze without revision", method: http.MethodPut, path: "/api/snoozes/42", body: `{}`},
		{name: "snooze without JSON", method: http.MethodPut, path: "/api/snoozes/42", body: `revision`},
		{name: "wake of something without a number", method: http.MethodDelete, path: "/api/snoozes/x"},
		{name: "self-review without commit", method: http.MethodPut, path: "/api/self-reviews/42", body: `{"headSha":""}`},
		{name: "endless link", method: http.MethodPost, path: "/api/follows", body: `{"link":"` + strings.Repeat("a", 64<<10) + `"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			desk := &deskStub{}

			response := send(New(Config{Desk: desk}), newRequestWithBody(test.method, test.path, test.body))

			if response.Code != http.StatusBadRequest || response.Body.String() != `{"error":{"code":"REQUEST_INVALID"}}` {
				t.Errorf("response = %d %s, want 400 REQUEST_INVALID", response.Code, response.Body)
			}
			if len(desk.changes) > 0 {
				t.Errorf("changes = %q, want none", desk.changes)
			}
		})
	}
}

func TestFollowSaysWhatIsWrongWithTheLink(t *testing.T) {
	tests := []struct {
		err        error
		wantStatus int
		wantCode   string
	}{
		{err: review.ErrLinkInvalid, wantStatus: http.StatusUnprocessableEntity, wantCode: "LINK_INVALID"},
		{err: review.ErrNotFound, wantStatus: http.StatusNotFound, wantCode: "MERGE_REQUEST_NOT_FOUND"},
	}
	for _, test := range tests {
		t.Run(test.wantCode, func(t *testing.T) {
			handler := New(Config{Desk: &deskStub{err: fmt.Errorf("follow: %w", test.err)}})

			response := send(handler, newRequestWithBody(http.MethodPost, "/api/follows", `{"link":"x"}`))

			if want := `{"error":{"code":"` + test.wantCode + `"}}`; response.Code != test.wantStatus || response.Body.String() != want {
				t.Errorf("response = %d %s, want %d %s", response.Code, response.Body, test.wantStatus, want)
			}
		})
	}
}
