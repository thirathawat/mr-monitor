package gitlab

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/thirathawat/mr-monitor/internal/review"
)

// mergeRequestFields are the fields of mergeRequestNode. All of them exist in the
// free edition of GitLab.
const mergeRequestFields = `
	id iid title webUrl state draft conflicts createdAt updatedAt
	sourceBranch targetBranch sourceProjectId targetProjectId diffHeadSha detailedMergeStatus
	resolvableDiscussionsCount resolvedDiscussionsCount
	project { fullPath }
	author { username }
	headPipeline { status }
	approvedBy { nodes { username } }
	reviewers { nodes { username mergeRequestInteraction { reviewState } } }`

// connection is one page of a list.
type connection[T any] struct {
	Nodes    []T `json:"nodes"`
	PageInfo struct {
		HasNextPage bool   `json:"hasNextPage"`
		EndCursor   string `json:"endCursor"`
	} `json:"pageInfo"`
}

// next returns the cursor of the next page, or nil after the last one.
func (c connection[T]) next() *string {
	if !c.PageInfo.HasNextPage {
		return nil
	}
	return &c.PageInfo.EndCursor
}

type mergeRequestNode struct {
	ID           string    `json:"id"`
	IID          string    `json:"iid"`
	Title        string    `json:"title"`
	WebURL       string    `json:"webUrl"`
	State        string    `json:"state"`
	Draft        bool      `json:"draft"`
	Conflicts    bool      `json:"conflicts"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	SourceBranch string    `json:"sourceBranch"`
	TargetBranch string    `json:"targetBranch"`
	// SourceProjectID is missing when the fork was deleted.
	SourceProjectID   int    `json:"sourceProjectId"`
	TargetProjectID   int    `json:"targetProjectId"`
	DiffHeadSHA       string `json:"diffHeadSha"`
	MergeStatus       string `json:"detailedMergeStatus"`
	ResolvableThreads int    `json:"resolvableDiscussionsCount"`
	ResolvedThreads   int    `json:"resolvedDiscussionsCount"`
	Project           struct {
		FullPath string `json:"fullPath"`
	} `json:"project"`
	Author       userNode                 `json:"author"`
	HeadPipeline *pipelineNode            `json:"headPipeline"`
	ApprovedBy   connection[userNode]     `json:"approvedBy"`
	Reviewers    connection[reviewerNode] `json:"reviewers"`
}

type userNode struct {
	Username string `json:"username"`
}

type pipelineNode struct {
	Status string `json:"status"`
}

type reviewerNode struct {
	Username    string           `json:"username"`
	Interaction *interactionNode `json:"mergeRequestInteraction"`
}

type interactionNode struct {
	ReviewState string `json:"reviewState"`
}

type discussionNode struct {
	Resolvable bool     `json:"resolvable"`
	Resolved   bool     `json:"resolved"`
	First      noteList `json:"first"`
	Last       noteList `json:"last"`
}

type noteList struct {
	Nodes []noteNode `json:"nodes"`
}

// noteFields are the fields of noteNode.
const noteFields = `system author { username }`

type noteNode struct {
	Author userNode `json:"author"`
	// System tells that GitLab wrote the note, as about a push that changed the
	// line. Its author is then the person who pushed.
	System bool `json:"system"`
}

// toThread returns the thread without what GitLab wrote in it. A thread starts
// with a comment, so that one is the last when no other is in reach.
func (n discussionNode) toThread() review.Thread {
	var thread review.Thread
	for _, note := range slices.Concat(n.First.Nodes, n.Last.Nodes) {
		if note.System {
			continue
		}
		if thread.StartedBy == "" {
			thread.StartedBy = note.Author.Username
		}
		thread.LastReplyBy = note.Author.Username
	}
	return thread
}

// mergeStatuses translates the reasons that lead to a step. GitLab knows more.
var mergeStatuses = map[string]review.MergeStatus{
	"MERGEABLE":         review.MergeStatusReady,
	"UNCHECKED":         review.MergeStatusChecking,
	"CHECKING":          review.MergeStatusChecking,
	"PREPARING":         review.MergeStatusChecking,
	"APPROVALS_SYNCING": review.MergeStatusChecking,
	"CONFLICT":          review.MergeStatusConflicts,
	"NEED_REBASE":       review.MergeStatusNeedsRebase,
	"CI_MUST_PASS":      review.MergeStatusNeedsPipeline,
	"CI_STILL_RUNNING":  review.MergeStatusPipelineRunning,
	"NOT_APPROVED":      review.MergeStatusNeedsApproval,
	"REQUESTED_CHANGES": review.MergeStatusChangesRequested,
}

var pipelines = map[string]review.Pipeline{
	"FAILED":               review.PipelineFailed,
	"CREATED":              review.PipelineRunning,
	"WAITING_FOR_RESOURCE": review.PipelineRunning,
	"WAITING_FOR_CALLBACK": review.PipelineRunning,
	"PREPARING":            review.PipelineRunning,
	"PENDING":              review.PipelineRunning,
	"RUNNING":              review.PipelineRunning,
	"CANCELING":            review.PipelineRunning,
	"SCHEDULED":            review.PipelineRunning,
	"MANUAL":               review.PipelineManual,
}

// verdicts translates what a reviewer said. Every other state still asks for the
// review.
var verdicts = map[string]review.Verdict{
	"REVIEWED":          review.VerdictCommented,
	"REQUESTED_CHANGES": review.VerdictChangesRequested,
	"APPROVED":          review.VerdictApproved,
}

// states translates every state that a merge request can be in. A locked one is
// being merged.
var states = map[string]review.State{
	"opened": review.StateOpen,
	"locked": review.StateOpen,
	"merged": review.StateMerged,
	"closed": review.StateClosed,
}

func (n mergeRequestNode) toMergeRequest() (review.MergeRequest, error) {
	id, err := parseID(n.ID)
	if err != nil {
		return review.MergeRequest{}, err
	}
	iid, err := strconv.Atoi(n.IID)
	if err != nil {
		return review.MergeRequest{}, fmt.Errorf("read the number of %s: %w", n.ID, err)
	}
	mergeRequest := review.MergeRequest{
		ID:            id,
		Project:       n.Project.FullPath,
		IID:           iid,
		Title:         n.Title,
		URL:           n.WebURL,
		Author:        n.Author.Username,
		State:         states[n.State],
		IsDraft:       n.Draft,
		HasConflicts:  n.Conflicts,
		CreatedAt:     n.CreatedAt,
		UpdatedAt:     n.UpdatedAt,
		SourceBranch:  n.SourceBranch,
		TargetBranch:  n.TargetBranch,
		IsFromFork:    n.SourceProjectID != n.TargetProjectID,
		HeadSHA:       n.DiffHeadSHA,
		MergeStatus:   mergeStatuses[n.MergeStatus],
		ApprovalCount: len(n.ApprovedBy.Nodes),
	}
	if n.HeadPipeline != nil {
		mergeRequest.Pipeline = pipelines[n.HeadPipeline.Status]
	}
	for _, reviewer := range n.Reviewers.Nodes {
		mergeRequest.Reviewers = append(mergeRequest.Reviewers, reviewer.toReviewer())
	}
	return mergeRequest, nil
}

func (n reviewerNode) toReviewer() review.Reviewer {
	reviewer := review.Reviewer{Username: n.Username}
	if n.Interaction != nil {
		reviewer.Verdict = verdicts[n.Interaction.ReviewState]
	}
	return reviewer
}

// parseID reads the number at the end of an ID such as
// gid://gitlab/MergeRequest/42.
func parseID(id string) (int64, error) {
	number, err := strconv.ParseInt(id[strings.LastIndex(id, "/")+1:], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("read the ID %q: %w", id, err)
	}
	return number, nil
}
