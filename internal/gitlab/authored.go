package gitlab

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/thirathawat/mr-monitor/internal/flow"
)

// FetchMerged returns the merge requests that the owner of the token wrote and that
// were merged after since.
func (c *Client) FetchMerged(ctx context.Context, since time.Time) ([]flow.MergeRequest, error) {
	return c.fetchAuthored(ctx, fmt.Sprintf("authoredMergeRequests(state: merged, mergedAfter: %q, first: 100, after: $after)", since.UTC().Format(time.RFC3339)))
}

// FetchUnmerged returns the open merge requests that the owner of the token wrote.
func (c *Client) FetchUnmerged(ctx context.Context) ([]flow.MergeRequest, error) {
	return c.fetchAuthored(ctx, openAuthored)
}

func (c *Client) fetchAuthored(ctx context.Context, list string) ([]flow.MergeRequest, error) {
	_, nodes, err := fetchOwn[authoredNode](ctx, c, list, authoredFields)
	if err != nil {
		return nil, err
	}
	mergeRequests := make([]flow.MergeRequest, 0, len(nodes))
	for _, node := range nodes {
		mergeRequest, err := node.toMergeRequest()
		if err != nil {
			return nil, err
		}
		mergeRequests = append(mergeRequests, mergeRequest)
	}
	return mergeRequests, nil
}

// authoredFields are the fields of authoredNode.
const authoredFields = `id iid title webUrl draft createdAt mergedAt project { fullPath }`

type authoredNode struct {
	ID        string    `json:"id"`
	IID       string    `json:"iid"`
	Title     string    `json:"title"`
	WebURL    string    `json:"webUrl"`
	Draft     bool      `json:"draft"`
	CreatedAt time.Time `json:"createdAt"`
	// MergedAt is null while the merge request is open.
	MergedAt time.Time `json:"mergedAt"`
	Project  struct {
		FullPath string `json:"fullPath"`
	} `json:"project"`
}

func (n authoredNode) toMergeRequest() (flow.MergeRequest, error) {
	id, err := parseID(n.ID)
	if err != nil {
		return flow.MergeRequest{}, err
	}
	iid, err := strconv.Atoi(n.IID)
	if err != nil {
		return flow.MergeRequest{}, fmt.Errorf("read the number of %s: %w", n.ID, err)
	}
	return flow.MergeRequest{
		ID:        id,
		Project:   n.Project.FullPath,
		IID:       iid,
		Title:     n.Title,
		URL:       n.WebURL,
		IsDraft:   n.Draft,
		CreatedAt: n.CreatedAt,
		MergedAt:  n.MergedAt,
	}, nil
}
