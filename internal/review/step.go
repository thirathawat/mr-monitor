package review

import "slices"

// Role is what the viewer has to do with a merge request.
type Role string

// The roles of a viewer.
const (
	RoleAuthor   Role = "AUTHOR"
	RoleReviewer Role = "REVIEWER"
	// RoleFollower has no part in the merge request and only wants to watch it.
	RoleFollower Role = "FOLLOWER"
)

// Step is what has to happen next to a merge request.
type Step string

// The steps that are up to the viewer.
const (
	StepResolveConflicts Step = "RESOLVE_CONFLICTS"
	StepRebase           Step = "REBASE"
	StepFixPipeline      Step = "FIX_PIPELINE"
	StepAddressChanges   Step = "ADDRESS_CHANGES"
	StepReply            Step = "REPLY"
	StepReview           Step = "REVIEW"
	StepReadReply        Step = "READ_REPLY"
	StepMerge            Step = "MERGE"
	// StepFindBlocker is for a reason that this app does not know, so that the
	// viewer looks at it and it is not taken for ready.
	StepFindBlocker Step = "FIND_BLOCKER"
	StepFinishDraft Step = "FINISH_DRAFT"
)

// The steps that are up to somebody else or to GitLab.
const (
	StepAwaitPipeline Step = "AWAIT_PIPELINE"
	StepAwaitApproval Step = "AWAIT_APPROVAL"
	StepAwaitReply    Step = "AWAIT_REPLY"
	StepAwaitCheck    Step = "AWAIT_CHECK"
	StepAwaitAuthor   Step = "AWAIT_AUTHOR"
	StepAwaitOthers   Step = "AWAIT_OTHERS"
)

// viewerSteps are the steps that put a merge request among those that wait for
// the viewer, the most pressing first.
var viewerSteps = []Step{
	StepResolveConflicts,
	StepRebase,
	StepFixPipeline,
	StepAddressChanges,
	StepReply,
	StepReview,
	StepReadReply,
	StepMerge,
	StepFindBlocker,
}

// nextStep tells what has to happen next to an open merge request, as seen by a
// viewer with this role.
func nextStep(mergeRequest MergeRequest, role Role, viewer string) Step {
	switch role {
	case RoleAuthor:
		return nextStepOfAuthor(mergeRequest, viewer)
	case RoleReviewer:
		return nextStepOfReviewer(mergeRequest, viewer)
	default:
		return StepAwaitOthers
	}
}

func nextStepOfAuthor(mergeRequest MergeRequest, viewer string) Step {
	status := mergeRequest.MergeStatus
	// GitLab says the same about a pipeline that waits for a person.
	isRunning := mergeRequest.Pipeline == PipelineRunning ||
		(status == MergeStatusPipelineRunning && mergeRequest.Pipeline != PipelineManual)
	switch {
	case mergeRequest.IsDraft:
		return StepFinishDraft
	case mergeRequest.HasConflicts || status == MergeStatusConflicts:
		return StepResolveConflicts
	case status == MergeStatusNeedsRebase:
		return StepRebase
	case mergeRequest.Pipeline == PipelineFailed || (status == MergeStatusNeedsPipeline && !isRunning):
		return StepFixPipeline
	case status == MergeStatusChangesRequested || slices.ContainsFunc(mergeRequest.Reviewers, asksForChanges):
		return StepAddressChanges
	case slices.ContainsFunc(mergeRequest.OpenThreads, func(t Thread) bool { return t.LastReplyBy != viewer }):
		return StepReply
	case isRunning:
		return StepAwaitPipeline
	case status == MergeStatusNeedsApproval || isReviewPending(mergeRequest):
		return StepAwaitApproval
	case len(mergeRequest.OpenThreads) > 0:
		return StepAwaitReply
	case status == MergeStatusChecking:
		return StepAwaitCheck
	case status == MergeStatusReady:
		return StepMerge
	default:
		return StepFindBlocker
	}
}

func nextStepOfReviewer(mergeRequest MergeRequest, viewer string) Step {
	isPending := slices.ContainsFunc(mergeRequest.Reviewers, func(r Reviewer) bool {
		return r.Username == viewer && r.Verdict == VerdictPending
	})
	switch {
	case mergeRequest.IsDraft:
		return StepAwaitAuthor
	case isPending:
		return StepReview
	case slices.ContainsFunc(mergeRequest.OpenThreads, func(t Thread) bool {
		return t.StartedBy == viewer && t.LastReplyBy != viewer
	}):
		return StepReadReply
	default:
		return StepAwaitAuthor
	}
}

func asksForChanges(reviewer Reviewer) bool { return reviewer.Verdict == VerdictChangesRequested }

// isReviewPending reports whether people were asked for a review and nobody
// approved. GitLab merges without it where a project requires no approval.
func isReviewPending(mergeRequest MergeRequest) bool {
	return len(mergeRequest.Reviewers) > 0 && mergeRequest.ApprovalCount == 0
}
