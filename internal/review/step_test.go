package review

import "testing"

const (
	viewer = "mint"
	other  = "ton"
)

// ready returns a merge request of the viewer that GitLab would merge.
func ready() MergeRequest {
	return MergeRequest{
		SourceBranch:  "topic",
		TargetBranch:  "main",
		Author:        viewer,
		State:         StateOpen,
		MergeStatus:   MergeStatusReady,
		Reviewers:     []Reviewer{{Username: other, Verdict: VerdictApproved}},
		ApprovalCount: 1,
	}
}

func TestNextStepOfAuthor(t *testing.T) {
	pending := []Reviewer{{Username: other}}
	asked := []Reviewer{{Username: other, Verdict: VerdictChangesRequested}}
	unanswered := []Thread{{StartedBy: other, LastReplyBy: other}}
	answered := []Thread{{StartedBy: other, LastReplyBy: viewer}}
	tests := []struct {
		name   string
		change func(*MergeRequest)
		want   Step
	}{
		{name: "nothing is in the way", change: func(*MergeRequest) {}, want: StepMerge},
		{name: "no reviewer was asked", change: func(m *MergeRequest) { m.Reviewers, m.ApprovalCount = nil, 0 }, want: StepMerge},
		{name: "draft with conflicts", change: func(m *MergeRequest) { m.IsDraft, m.HasConflicts = true, true }, want: StepFinishDraft},
		{name: "conflicts behind another reason", change: func(m *MergeRequest) { m.MergeStatus, m.HasConflicts = MergeStatusNeedsApproval, true }, want: StepResolveConflicts},
		{name: "conflicts as the reason", change: func(m *MergeRequest) { m.MergeStatus = MergeStatusConflicts }, want: StepResolveConflicts},
		{name: "rebase needed", change: func(m *MergeRequest) { m.MergeStatus = MergeStatusNeedsRebase }, want: StepRebase},
		{name: "failed pipeline that GitLab does not require", change: func(m *MergeRequest) { m.Pipeline = PipelineFailed }, want: StepFixPipeline},
		{name: "required pipeline that did not run", change: func(m *MergeRequest) { m.MergeStatus = MergeStatusNeedsPipeline }, want: StepFixPipeline},
		{name: "required pipeline that runs", change: func(m *MergeRequest) { m.MergeStatus, m.Pipeline = MergeStatusNeedsPipeline, PipelineRunning }, want: StepAwaitPipeline},
		{name: "GitLab waits for a pipeline whose state is not known", change: func(m *MergeRequest) { m.MergeStatus = MergeStatusPipelineRunning }, want: StepAwaitPipeline},
		{name: "GitLab waits for a job that a person starts", change: func(m *MergeRequest) { m.MergeStatus, m.Pipeline = MergeStatusPipelineRunning, PipelineManual }, want: StepFindBlocker},
		{name: "reviewer asked for changes", change: func(m *MergeRequest) { m.Reviewers = asked }, want: StepAddressChanges},
		{name: "GitLab says that changes are asked for", change: func(m *MergeRequest) { m.MergeStatus = MergeStatusChangesRequested }, want: StepAddressChanges},
		{name: "thread that somebody else wrote in last", change: func(m *MergeRequest) { m.OpenThreads = unanswered }, want: StepReply},
		{name: "unanswered thread while the pipeline runs", change: func(m *MergeRequest) { m.OpenThreads, m.Pipeline = unanswered, PipelineRunning }, want: StepReply},
		{name: "answered thread", change: func(m *MergeRequest) { m.OpenThreads = answered }, want: StepAwaitReply},
		{name: "answered thread that GitLab requires to be resolved", change: func(m *MergeRequest) { m.MergeStatus, m.OpenThreads = MergeStatusUnknown, answered }, want: StepAwaitReply},
		{name: "nobody approved what GitLab would merge", change: func(m *MergeRequest) { m.Reviewers, m.ApprovalCount = pending, 0 }, want: StepAwaitApproval},
		{name: "approval of somebody who was not asked", change: func(m *MergeRequest) { m.Reviewers = pending }, want: StepMerge},
		{name: "more approvals needed", change: func(m *MergeRequest) { m.MergeStatus = MergeStatusNeedsApproval }, want: StepAwaitApproval},
		{name: "GitLab is still checking", change: func(m *MergeRequest) { m.MergeStatus = MergeStatusChecking }, want: StepAwaitCheck},
		{name: "reason that is not known", change: func(m *MergeRequest) { m.MergeStatus = MergeStatusUnknown }, want: StepFindBlocker},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mergeRequest := ready()
			test.change(&mergeRequest)
			if got := nextStep(mergeRequest, RoleAuthor, viewer); got != test.want {
				t.Errorf("nextStep() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestNextStepOfReviewer(t *testing.T) {
	tests := []struct {
		name    string
		verdict Verdict
		isDraft bool
		threads []Thread
		want    Step
	}{
		{name: "not reviewed yet", verdict: VerdictPending, want: StepReview},
		{name: "not reviewed yet, with an answer to read", verdict: VerdictPending, threads: []Thread{{StartedBy: viewer, LastReplyBy: other}}, want: StepReview},
		{name: "draft", verdict: VerdictPending, isDraft: true, want: StepAwaitAuthor},
		{name: "commented", verdict: VerdictCommented, want: StepAwaitAuthor},
		{name: "asked for changes", verdict: VerdictChangesRequested, want: StepAwaitAuthor},
		{name: "approved", verdict: VerdictApproved, want: StepAwaitAuthor},
		{name: "answer in an own thread", verdict: VerdictCommented, threads: []Thread{{StartedBy: viewer, LastReplyBy: other}}, want: StepReadReply},
		{name: "own thread without an answer", verdict: VerdictCommented, threads: []Thread{{StartedBy: viewer, LastReplyBy: viewer}}, want: StepAwaitAuthor},
		{name: "thread of somebody else", verdict: VerdictCommented, threads: []Thread{{StartedBy: other, LastReplyBy: other}}, want: StepAwaitAuthor},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mergeRequest := MergeRequest{
				Author:      other,
				State:       StateOpen,
				IsDraft:     test.isDraft,
				Reviewers:   []Reviewer{{Username: "somebody", Verdict: VerdictApproved}, {Username: viewer, Verdict: test.verdict}},
				OpenThreads: test.threads,
			}
			if got := nextStep(mergeRequest, RoleReviewer, viewer); got != test.want {
				t.Errorf("nextStep() = %v, want %v", got, test.want)
			}
		})
	}
}
