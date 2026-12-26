// Package review decides for whom a merge request waits and what that person has
// to do next.
package review

import "time"

// MergeRequest is what GitLab knows about a merge request. Its zero values mean
// that GitLab did not say.
type MergeRequest struct {
	ID int64
	// Project is the path of the project with its groups, and IID the number of
	// the merge request in it.
	Project      string
	IID          int
	Title        string
	URL          string
	Author       string
	State        State
	IsDraft      bool
	HasConflicts bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
	SourceBranch string
	TargetBranch string
	// IsFromFork tells that the source branch is in another project.
	IsFromFork    bool
	HeadSHA       string
	MergeStatus   MergeStatus
	Pipeline      Pipeline
	Reviewers     []Reviewer
	ApprovalCount int
	// OpenThreads are the threads that nobody resolved.
	OpenThreads []Thread
}

// State tells whether a merge request is still open.
type State string

// The states of a merge request.
const (
	StateOpen   State = "OPEN"
	StateMerged State = "MERGED"
	StateClosed State = "CLOSED"
)

// MergeStatus is the first thing that keeps GitLab from merging. The zero value
// is a reason that this package does not know.
type MergeStatus int

// The reasons that lead to a step of their own.
const (
	MergeStatusUnknown MergeStatus = iota
	MergeStatusReady
	MergeStatusChecking
	MergeStatusConflicts
	MergeStatusNeedsRebase
	MergeStatusNeedsPipeline
	MergeStatusPipelineRunning
	MergeStatusNeedsApproval
	MergeStatusChangesRequested
)

// Pipeline is how far the latest pipeline got. The zero value also stands for a
// merge request without one.
type Pipeline int

// The results that matter to the next step.
const (
	PipelineOther Pipeline = iota
	PipelineRunning
	PipelineFailed
	// PipelineManual waits for a person to start a job.
	PipelineManual
)

// Reviewer is a person who was asked for a review.
type Reviewer struct {
	Username string
	Verdict  Verdict
}

// Verdict is what a reviewer said so far. In the zero value the review is still
// to be done, also after GitLab withdrew an approval.
type Verdict int

// The verdicts of a reviewer.
const (
	VerdictPending Verdict = iota
	VerdictCommented
	VerdictChangesRequested
	VerdictApproved
)

// Thread is a discussion that can be resolved.
type Thread struct {
	StartedBy   string
	LastReplyBy string
}
