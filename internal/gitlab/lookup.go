package gitlab

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/thirathawat/mr-monitor/internal/review"
)

// maxLookups is how many merge requests one question may name. GitLab counts
// about 36 points for each of them and allows 200 points, or 250 with a token.
const maxLookups = 5

// FetchByID returns the merge requests that the owner of the token can still see.
// It leaves their threads out.
func (c *Client) FetchByID(ctx context.Context, ids []int64) ([]review.MergeRequest, error) {
	var mergeRequests []review.MergeRequest
	for part := range slices.Chunk(ids, maxLookups) {
		found, err := c.lookUp(ctx, part)
		if err != nil {
			return nil, fmt.Errorf("read merge requests by ID: %w", err)
		}
		mergeRequests = append(mergeRequests, found...)
	}
	return mergeRequests, nil
}

// lookUp asks for each ID under a name of its own, because GitLab has no list of
// merge requests by ID.
func (c *Client) lookUp(ctx context.Context, ids []int64) ([]review.MergeRequest, error) {
	var parameters, fields strings.Builder
	variables := map[string]any{}
	for i, id := range ids {
		fmt.Fprintf(&parameters, "$id%d: MergeRequestID! ", i)
		fmt.Fprintf(&fields, "m%d: mergeRequest(id: $id%d) { %s }\n", i, i, mergeRequestFields)
		variables[fmt.Sprintf("id%d", i)] = fmt.Sprintf("gid://gitlab/MergeRequest/%d", id)
	}
	var data map[string]*mergeRequestNode
	question := fmt.Sprintf("query(%s) {\n%s}", parameters.String(), fields.String())
	if err := c.query(ctx, question, variables, &data); err != nil {
		return nil, err
	}
	var mergeRequests []review.MergeRequest
	for i := range ids {
		node := data[fmt.Sprintf("m%d", i)]
		if node == nil {
			continue
		}
		mergeRequest, err := node.toMergeRequest()
		if err != nil {
			return nil, err
		}
		mergeRequests = append(mergeRequests, mergeRequest)
	}
	return mergeRequests, nil
}

// mergeRequestPath matches what follows the address of a GitLab in the link to a
// merge request, also on one of its tabs.
var mergeRequestPath = regexp.MustCompile(`^/([^?#]+?)/-/merge_requests/(\d+)(?:[/?#]|$)`)

// FindID returns the ID of the merge request at a link as people copy it from the
// address bar.
func (c *Client) FindID(ctx context.Context, link string) (int64, error) {
	path, isHere := strings.CutPrefix(strings.TrimSpace(link), c.baseURL)
	parts := mergeRequestPath.FindStringSubmatch(path)
	if !isHere || parts == nil {
		return 0, review.ErrLinkInvalid
	}
	const question = `query($project: ID!, $iid: String!) {
		project(fullPath: $project) { mergeRequest(iid: $iid) { id } }
	}`
	var data struct {
		Project struct {
			MergeRequest *struct {
				ID string `json:"id"`
			} `json:"mergeRequest"`
		} `json:"project"`
	}
	variables := map[string]any{"project": parts[1], "iid": parts[2]}
	if err := c.query(ctx, question, variables, &data); err != nil {
		return 0, fmt.Errorf("find a merge request: %w", err)
	}
	if data.Project.MergeRequest == nil {
		return 0, review.ErrNotFound
	}
	return parseID(data.Project.MergeRequest.ID)
}
