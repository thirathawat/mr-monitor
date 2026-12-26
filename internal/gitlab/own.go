package gitlab

import (
	"context"
	"fmt"
)

// fetchOwn returns the username of the owner of the token and every node of one of
// their lists. The list says which one with its arguments, among them the size of a
// page and after: $after. The fields are those of T.
func fetchOwn[T any](ctx context.Context, c *Client, list, fields string) (viewer string, nodes []T, err error) {
	question := `query($after: String) {
		currentUser {
			username
			mergeRequests: ` + list + ` {
				pageInfo { hasNextPage endCursor }
				nodes { ` + fields + ` }
			}
		}
	}`
	var after *string
	for {
		var data struct {
			CurrentUser *struct {
				Username      string        `json:"username"`
				MergeRequests connection[T] `json:"mergeRequests"`
			} `json:"currentUser"`
		}
		if err := c.query(ctx, question, map[string]any{"after": after}, &data); err != nil {
			return "", nil, fmt.Errorf("read %s: %w", list, err)
		}
		if data.CurrentUser == nil {
			return "", nil, ErrTokenRejected
		}
		nodes = append(nodes, data.CurrentUser.MergeRequests.Nodes...)
		after = data.CurrentUser.MergeRequests.next()
		if after == nil {
			return data.CurrentUser.Username, nodes, nil
		}
	}
}
