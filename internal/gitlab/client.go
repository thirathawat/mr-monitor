// Package gitlab reads merge requests from GitLab. It sends no request that
// changes anything there.
package gitlab

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// The reasons for which GitLab gives no answer.
var (
	// ErrTokenRejected tells that the token is wrong, expired or revoked.
	ErrTokenRejected = errors.New("GitLab rejected the token")
	// ErrAccessDenied tells that the token lacks the scope to read.
	ErrAccessDenied = errors.New("GitLab denied access")
	// ErrUnavailable tells that there was no usable answer, as when GitLab is
	// down or the address belongs to something else.
	ErrUnavailable = errors.New("GitLab is not available")
	// ErrQueryRefused tells that GitLab does not support the question, as one of
	// an old version.
	ErrQueryRefused = errors.New("GitLab refused the query")
	// errNothingThere comes with ErrUnavailable. A question about something that may
	// be missing can tell it apart.
	errNothingThere = errors.New("nothing is at this address")
)

const (
	answerTimeout = 20 * time.Second
	// maxAnswerBytes is far above the largest page that is asked for.
	maxAnswerBytes = 16 << 20
)

// Client reads from one GitLab with the token of one person. It is safe for
// concurrent use.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// NewClient returns a client of the GitLab at baseURL, which has no slash at its
// end.
func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: baseURL,
		token:   token,
		http: &http.Client{
			Timeout: answerTimeout,
			// The token must not travel to another address.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// query asks a GraphQL question and decodes its data into target.
func (c *Client) query(ctx context.Context, question string, variables map[string]any, target any) error {
	body, err := json.Marshal(map[string]any{"query": question, "variables": variables})
	if err != nil {
		return fmt.Errorf("encode the query: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/graphql", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("prepare the query: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	data, err := c.send(request)
	if err != nil {
		return err
	}
	var answer struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return fmt.Errorf("%w: decode the answer: %w", ErrUnavailable, err)
	}
	if len(answer.Errors) > 0 {
		return fmt.Errorf("%w: %s", ErrQueryRefused, answer.Errors[0].Message)
	}
	if err := json.Unmarshal(answer.Data, target); err != nil {
		return fmt.Errorf("%w: decode the data: %w", ErrUnavailable, err)
	}
	return nil
}

// get asks the REST API and decodes the answer into target, unless that is nil.
func (c *Client) get(ctx context.Context, path string, target any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("prepare the request: %w", err)
	}
	data, err := c.send(request)
	if err != nil || target == nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("%w: decode the answer: %w", ErrUnavailable, err)
	}
	return nil
}

// send adds the token to the request and returns the body of a good answer.
func (c *Client) send(request *http.Request) ([]byte, error) {
	request.Header.Set("Authorization", "Bearer "+c.token)
	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	// Everything needed was read by then, so nothing can get lost.
	defer func() { _ = response.Body.Close() }()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return nil, ErrTokenRejected
	case http.StatusForbidden:
		return nil, ErrAccessDenied
	case http.StatusNotFound:
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, errNothingThere)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnavailable, response.Status)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxAnswerBytes))
	if err != nil {
		return nil, fmt.Errorf("%w: read the answer: %w", ErrUnavailable, err)
	}
	return data, nil
}
