package review

import (
	"cmp"
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"
)

// sourceStub answers with what a test prepared.
type sourceStub struct {
	open   Open
	byLink map[string]MergeRequest
	err    error
}

func (s *sourceStub) FetchOpen(context.Context) (Open, error) { return s.open, s.err }

func (s *sourceStub) FetchByID(_ context.Context, ids []int64) ([]MergeRequest, error) {
	var found []MergeRequest
	for _, mergeRequest := range s.byLink {
		if slices.Contains(ids, mergeRequest.ID) {
			found = append(found, mergeRequest)
		}
	}
	slices.SortFunc(found, func(a, b MergeRequest) int { return cmp.Compare(a.ID, b.ID) })
	return found, nil
}

func (s *sourceStub) FindID(_ context.Context, link string) (int64, error) {
	mergeRequest, ok := s.byLink[link]
	if !ok {
		return 0, ErrNotFound
	}
	return mergeRequest.ID, nil
}

// projects lists the project of each item, which the tests use as a name.
func projects(items []Item) []string {
	names := []string{}
	for _, item := range items {
		names = append(names, item.Project)
	}
	return names
}

func TestLoadSortsMergeRequestsByWhomTheyWaitFor(t *testing.T) {
	day := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	named := func(name string, id int64, createdAt time.Time, change func(*MergeRequest)) MergeRequest {
		mergeRequest := ready()
		mergeRequest.ID, mergeRequest.Project, mergeRequest.CreatedAt = id, name, createdAt
		change(&mergeRequest)
		return mergeRequest
	}
	toReview := func(m *MergeRequest) { m.Author, m.Reviewers = other, []Reviewer{{Username: viewer}} }
	desk := NewDesk(&sourceStub{open: Open{
		Viewer: viewer,
		Authored: []MergeRequest{
			named("newer-merge", 1, day.Add(time.Hour), unchanged),
			named("older-merge", 2, day, unchanged),
			named("conflict", 3, day, func(m *MergeRequest) { m.HasConflicts = true }),
			named("running", 4, day, func(m *MergeRequest) { m.Pipeline = PipelineRunning }),
			named("draft", 5, day, func(m *MergeRequest) { m.IsDraft = true }),
			named("own-review", 6, day, func(m *MergeRequest) { m.Reviewers = []Reviewer{{Username: viewer}}; m.ApprovalCount = 0 }),
		},
		ReviewRequested: []MergeRequest{
			named("own-review", 6, day, func(m *MergeRequest) { m.Reviewers = []Reviewer{{Username: viewer}}; m.ApprovalCount = 0 }),
			named("review", 7, day, toReview),
		},
	}}, &markStoreStub{})

	queue, err := desk.Load(t.Context())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	for _, group := range []struct {
		name  string
		items []Item
		want  []string
	}{
		{name: "Yours", items: queue.Yours, want: []string{"conflict", "review", "older-merge", "newer-merge"}},
		{name: "Waiting", items: queue.Waiting, want: []string{"running", "own-review"}},
		{name: "Drafts", items: queue.Drafts, want: []string{"draft"}},
	} {
		if got := projects(group.items); !reflect.DeepEqual(got, group.want) {
			t.Errorf("Load().%s = %v, want %v", group.name, got, group.want)
		}
	}
}

// The order of the first list is the order in the queue.
func TestLoadShowsWhatIsUpToTheViewerInOrder(t *testing.T) {
	authored := func(change func(*MergeRequest)) Open {
		mergeRequest := ready()
		change(&mergeRequest)
		return Open{
			Viewer:   viewer,
			Authored: []MergeRequest{mergeRequest},
		}
	}
	toReview := func(verdict Verdict, threads ...Thread) Open {
		return Open{
			Viewer: viewer,
			ReviewRequested: []MergeRequest{{
				Author:      other,
				State:       StateOpen,
				Reviewers:   []Reviewer{{Username: viewer, Verdict: verdict}},
				OpenThreads: threads,
			}},
		}
	}
	yours := []struct {
		step Step
		open Open
	}{
		{step: StepResolveConflicts, open: authored(func(m *MergeRequest) { m.HasConflicts = true })},
		{step: StepRebase, open: authored(func(m *MergeRequest) { m.MergeStatus = MergeStatusNeedsRebase })},
		{step: StepFixPipeline, open: authored(func(m *MergeRequest) { m.Pipeline = PipelineFailed })},
		{step: StepAddressChanges, open: authored(func(m *MergeRequest) { m.MergeStatus = MergeStatusChangesRequested })},
		{step: StepReply, open: authored(func(m *MergeRequest) { m.OpenThreads = []Thread{{StartedBy: other, LastReplyBy: other}} })},
		{step: StepReview, open: toReview(VerdictPending)},
		{step: StepReadReply, open: toReview(VerdictCommented, Thread{StartedBy: viewer, LastReplyBy: other})},
		{step: StepMerge, open: authored(func(*MergeRequest) {})},
		{step: StepFindBlocker, open: authored(func(m *MergeRequest) { m.MergeStatus = MergeStatusUnknown })},
	}
	var everything Open
	var want []Step
	for i, test := range slices.Backward(yours) {
		for _, list := range [][]MergeRequest{test.open.Authored, test.open.ReviewRequested} {
			for j := range list {
				list[j].ID = int64(i)
			}
		}
		everything.Viewer = viewer
		everything.Authored = append(everything.Authored, test.open.Authored...)
		everything.ReviewRequested = append(everything.ReviewRequested, test.open.ReviewRequested...)
	}
	for _, test := range yours {
		want = append(want, test.step)
	}

	queue := load(t, NewDesk(&sourceStub{open: everything}, &markStoreStub{}))

	var got []Step
	for _, item := range queue.Yours {
		got = append(got, item.Step)
	}
	if !slices.Equal(got, want) {
		t.Errorf("steps of Load().Yours = %v, want %v", got, want)
	}
}

func TestLoadReturnsTheErrorOfTheSource(t *testing.T) {
	broken := errors.New("broken")
	if _, err := NewDesk(&sourceStub{err: broken}, &markStoreStub{}).Load(t.Context()); !errors.Is(err, broken) {
		t.Errorf("Load() error = %v, want %v", err, broken)
	}
}
