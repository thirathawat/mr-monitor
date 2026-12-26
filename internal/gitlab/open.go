package gitlab

import (
	"context"
	"fmt"

	"github.com/thirathawat/mr-monitor/internal/review"
)

// The lists of the current user that hold their open merge requests.
const (
	openAuthored        = "authoredMergeRequests(state: opened, first: 50, after: $after)"
	openReviewRequested = "reviewRequestedMergeRequests(state: opened, first: 50, after: $after)"
)

// FetchOpen returns the open merge requests that the owner of the token wrote or
// was asked to review.
func (c *Client) FetchOpen(ctx context.Context) (review.Open, error) {
	viewer, authored, err := c.fetchList(ctx, openAuthored)
	if err != nil {
		return review.Open{}, err
	}
	_, reviewRequested, err := c.fetchList(ctx, openReviewRequested)
	if err != nil {
		return review.Open{}, err
	}
	return review.Open{
		Viewer:          viewer,
		Authored:        authored,
		ReviewRequested: reviewRequested,
	}, nil
}

// fetchList returns the username of the owner of the token and the merge requests in
// one of their lists.
func (c *Client) fetchList(ctx context.Context, list string) (viewer string, mergeRequests []review.MergeRequest, err error) {
	viewer, nodes, err := fetchOwn[mergeRequestNode](ctx, c, list, mergeRequestFields)
	if err != nil {
		return "", nil, err
	}
	for _, node := range nodes {
		mergeRequest, err := c.fetchDetails(ctx, node)
		if err != nil {
			return "", nil, err
		}
		mergeRequests = append(mergeRequests, mergeRequest)
	}
	return viewer, mergeRequests, nil
}

// fetchDetails converts node and reads its open threads. Threads have queries of
// their own, because asking for those of a whole page takes GitLab many seconds.
func (c *Client) fetchDetails(ctx context.Context, node mergeRequestNode) (review.MergeRequest, error) {
	mergeRequest, err := node.toMergeRequest()
	if err != nil {
		return review.MergeRequest{}, err
	}
	if node.ResolvableThreads <= node.ResolvedThreads {
		return mergeRequest, nil
	}
	mergeRequest.OpenThreads, err = c.fetchOpenThreads(ctx, node.ID)
	return mergeRequest, err
}

func (c *Client) fetchOpenThreads(ctx context.Context, id string) ([]review.Thread, error) {
	question := `query($id: MergeRequestID!, $after: String) {
		mergeRequest(id: $id) {
			discussions(first: 100, after: $after) {
				pageInfo { hasNextPage endCursor }
				nodes {
					resolvable
					resolved
					first: notes(first: 1) { nodes { ` + noteFields + ` } }
					last: notes(last: 10) { nodes { ` + noteFields + ` } }
				}
			}
		}
	}`
	var threads []review.Thread
	var after *string
	for {
		var data struct {
			// MergeRequest is missing when it was deleted a moment ago.
			MergeRequest struct {
				Discussions connection[discussionNode] `json:"discussions"`
			} `json:"mergeRequest"`
		}
		if err := c.query(ctx, question, map[string]any{"id": id, "after": after}, &data); err != nil {
			return nil, fmt.Errorf("read the threads of %s: %w", id, err)
		}
		for _, node := range data.MergeRequest.Discussions.Nodes {
			if node.Resolvable && !node.Resolved {
				threads = append(threads, node.toThread())
			}
		}
		after = data.MergeRequest.Discussions.next()
		if after == nil {
			return threads, nil
		}
	}
}
