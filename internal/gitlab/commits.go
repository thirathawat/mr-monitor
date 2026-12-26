package gitlab

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net/url"
	"strconv"
	"time"

	"github.com/thirathawat/mr-monitor/internal/delivery"
)

const commitsPerPage = 100

// changeFields are the fields of changeNode.
const changeFields = `
	id
	project { fullPath }
	commits: commitsWithoutMergeCommits(first: 100) {
		pageInfo { hasNextPage }
		nodes { authorEmail authoredDate committedDate }
	}`

// FetchChanges returns the open merge requests that the owner of the token wrote,
// with up to 100 of their commits.
func (c *Client) FetchChanges(ctx context.Context) ([]delivery.Change, error) {
	_, nodes, err := fetchOwn[changeNode](ctx, c, openAuthored, changeFields)
	if err != nil {
		return nil, err
	}
	changes := make([]delivery.Change, 0, len(nodes))
	for _, node := range nodes {
		change, err := node.toChange()
		if err != nil {
			return nil, err
		}
		changes = append(changes, change)
	}
	return changes, nil
}

type changeNode struct {
	ID      string `json:"id"`
	Project struct {
		FullPath string `json:"fullPath"`
	} `json:"project"`
	Commits connection[commitNode] `json:"commits"`
}

type commitNode struct {
	AuthorEmail   string    `json:"authorEmail"`
	AuthoredDate  time.Time `json:"authoredDate"`
	CommittedDate time.Time `json:"committedDate"`
}

func (n changeNode) toChange() (delivery.Change, error) {
	id, err := parseID(n.ID)
	if err != nil {
		return delivery.Change{}, err
	}
	change := delivery.Change{
		MergeRequestID: id,
		Project:        n.Project.FullPath,
		HasMoreCommits: n.Commits.PageInfo.HasNextPage,
	}
	for _, commit := range n.Commits.Nodes {
		change.Commits = append(change.Commits, delivery.Commit{
			AuthorEmail: commit.AuthorEmail,
			AuthoredAt:  commit.AuthoredDate,
			CommittedAt: commit.CommittedDate,
		})
	}
	return change, nil
}

// BranchCommits yields the commits of a branch since a time, the newest first. It
// reads a page only when somebody wants to see it.
func (c *Client) BranchCommits(ctx context.Context, project, branch string, since time.Time) iter.Seq2[delivery.Commit, error] {
	return func(yield func(delivery.Commit, error) bool) {
		for page := 1; ; page++ {
			commits, err := c.fetchBranchPage(ctx, project, branch, since, page)
			if err != nil {
				yield(delivery.Commit{}, err)
				return
			}
			for _, commit := range commits {
				if !yield(commit, nil) {
					return
				}
			}
			if len(commits) < commitsPerPage {
				return
			}
		}
	}
}

func (c *Client) fetchBranchPage(ctx context.Context, project, branch string, since time.Time, page int) ([]delivery.Commit, error) {
	parameters := url.Values{
		"ref_name": {branch},
		"since":    {since.UTC().Format(time.RFC3339)},
		"per_page": {strconv.Itoa(commitsPerPage)},
		"page":     {strconv.Itoa(page)},
	}
	var nodes []struct {
		AuthorEmail   string    `json:"author_email"`
		AuthoredDate  time.Time `json:"authored_date"`
		CommittedDate time.Time `json:"committed_date"`
	}
	err := c.get(ctx, repositoryPath(project)+"/commits?"+parameters.Encode(), &nodes)
	if errors.Is(err, ErrAccessDenied) {
		// A project can hide its code from people who see its merge requests.
		return nil, delivery.ErrBranchNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read commits: %w", err)
	}
	if page == 1 && len(nodes) == 0 {
		return nil, c.checkBranch(ctx, project, branch)
	}
	commits := make([]delivery.Commit, 0, len(nodes))
	for _, node := range nodes {
		commits = append(commits, delivery.Commit{
			AuthorEmail: node.AuthorEmail,
			AuthoredAt:  node.AuthoredDate,
			CommittedAt: node.CommittedDate,
		})
	}
	return commits, nil
}

// checkBranch tells a branch that does not exist from one without new commits,
// because GitLab lists no commits for both.
func (c *Client) checkBranch(ctx context.Context, project, branch string) error {
	err := c.get(ctx, repositoryPath(project)+"/branches/"+url.PathEscape(branch), nil)
	if errors.Is(err, errNothingThere) {
		return delivery.ErrBranchNotFound
	}
	return err
}

func repositoryPath(project string) string {
	return "/api/v4/projects/" + url.PathEscape(project) + "/repository"
}
