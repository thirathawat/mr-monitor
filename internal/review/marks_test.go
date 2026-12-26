package review

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"
)

// markStoreStub keeps marks in memory.
type markStoreStub struct {
	marks []Mark
	err   error
}

func (s *markStoreStub) List(context.Context) ([]Mark, error) { return s.marks, s.err }

func (s *markStoreStub) Save(ctx context.Context, mark Mark) error {
	if err := s.Delete(ctx, mark.MergeRequestID, mark.Kind); err != nil {
		return err
	}
	s.marks = append(s.marks, mark)
	return s.err
}

func (s *markStoreStub) Delete(_ context.Context, id int64, kind MarkKind) error {
	kept := []Mark{}
	for _, mark := range s.marks {
		if mark.MergeRequestID != id || mark.Kind != kind {
			kept = append(kept, mark)
		}
	}
	s.marks = kept
	return s.err
}

func (s *markStoreStub) DeleteExact(ctx context.Context, mark Mark) error {
	if !slices.Contains(s.marks, mark) {
		return s.err
	}
	return s.Delete(ctx, mark.MergeRequestID, mark.Kind)
}

func (s *markStoreStub) ReplaceExact(_ context.Context, mark Mark, value string) error {
	if i := slices.Index(s.marks, mark); i >= 0 {
		s.marks[i].Value = value
	}
	return s.err
}

// busyStoreStub is a store that somebody changes between the reading of the marks
// and what a load does with them.
type busyStoreStub struct {
	markStoreStub
	// meanwhile are the marks that somebody else leaves.
	meanwhile []Mark
}

func (s *busyStoreStub) List(context.Context) ([]Mark, error) {
	marks := s.marks
	s.marks = slices.Clone(s.meanwhile)
	return marks, s.err
}

// load returns the queue of a desk and fails the test when there is none.
func load(t *testing.T, desk *Desk) Queue {
	t.Helper()
	queue, err := desk.Load(t.Context())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	return queue
}

func TestSnoozedMergeRequestComesBackWhenItChanges(t *testing.T) {
	updatedAt := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name        string
		change      func(*MergeRequest)
		wantSnoozed bool
	}{
		{name: "unchanged", change: func(*MergeRequest) {}, wantSnoozed: true},
		// GitLab checks again after every push to the target branch.
		{name: "GitLab checks again", change: func(m *MergeRequest) { m.MergeStatus = MergeStatusChecking }, wantSnoozed: true},
		{name: "new activity while GitLab checks", change: func(m *MergeRequest) {
			m.UpdatedAt, m.MergeStatus = updatedAt.Add(time.Second), MergeStatusChecking
		}},
		{name: "new activity", change: func(m *MergeRequest) { m.UpdatedAt = updatedAt.Add(time.Second) }},
		{name: "another step without activity", change: func(m *MergeRequest) { m.Pipeline = PipelineFailed }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mergeRequest := ready()
			mergeRequest.ID, mergeRequest.UpdatedAt = 1, updatedAt
			source := &sourceStub{open: Open{
				Viewer:   viewer,
				Authored: []MergeRequest{mergeRequest},
			}}
			desk := NewDesk(source, &markStoreStub{})
			shown := load(t, desk).Yours[0]
			if err := desk.Snooze(t.Context(), shown.ID, shown.Revision); err != nil {
				t.Fatalf("Snooze() error = %v", err)
			}

			test.change(&source.open.Authored[0])
			queue := load(t, desk)

			if got := len(queue.Snoozed) == 1; got != test.wantSnoozed {
				t.Errorf("Load() = %d snoozed and %d yours, want snoozed = %t", len(queue.Snoozed), len(queue.Yours), test.wantSnoozed)
			}
		})
	}
}

func TestSnoozeDuringACheckOutlastsIt(t *testing.T) {
	mergeRequest := ready()
	mergeRequest.ID, mergeRequest.MergeStatus = 1, MergeStatusChecking
	source := &sourceStub{open: Open{
		Viewer:   viewer,
		Authored: []MergeRequest{mergeRequest},
	}}
	desk := NewDesk(source, &markStoreStub{})
	if err := desk.Snooze(t.Context(), 1, load(t, desk).Waiting[0].Revision); err != nil {
		t.Fatalf("Snooze() error = %v", err)
	}

	source.open.Authored[0].MergeStatus = MergeStatusReady
	if got := len(load(t, desk).Snoozed); got != 1 {
		t.Errorf("Load().Snoozed has %d merge requests after the check, want 1", got)
	}

	// The first load after the check is the one that settles what was snoozed.
	source.open.Authored[0].MergeStatus = MergeStatusConflicts
	if got := len(load(t, desk).Snoozed); got != 0 {
		t.Errorf("Load().Snoozed has %d merge requests after a conflict, want 0", got)
	}
}

func TestSnoozeDuringACheckEndsWithAnActivity(t *testing.T) {
	mergeRequest := ready()
	mergeRequest.ID, mergeRequest.MergeStatus = 1, MergeStatusChecking
	source := &sourceStub{open: Open{
		Viewer:   viewer,
		Authored: []MergeRequest{mergeRequest},
	}}
	desk := NewDesk(source, &markStoreStub{})
	if err := desk.Snooze(t.Context(), 1, load(t, desk).Waiting[0].Revision); err != nil {
		t.Fatalf("Snooze() error = %v", err)
	}

	source.open.Authored[0].MergeStatus = MergeStatusReady
	source.open.Authored[0].UpdatedAt = mergeRequest.UpdatedAt.Add(time.Second)

	if got := len(load(t, desk).Snoozed); got != 0 {
		t.Errorf("Load().Snoozed has %d merge requests after an activity, want 0", got)
	}
}

func TestSnoozeStaysOverWhenTheOldStateComesBack(t *testing.T) {
	mergeRequest := ready()
	mergeRequest.ID = 1
	source := &sourceStub{open: Open{
		Viewer:   viewer,
		Authored: []MergeRequest{mergeRequest},
	}}
	marks := &markStoreStub{}
	desk := NewDesk(source, marks)
	if err := desk.Snooze(t.Context(), 1, load(t, desk).Yours[0].Revision); err != nil {
		t.Fatalf("Snooze() error = %v", err)
	}

	source.open.Authored[0].Pipeline = PipelineFailed
	load(t, desk)
	source.open.Authored[0].Pipeline = PipelineOther

	if got := len(load(t, desk).Yours); got != 1 || len(marks.marks) != 0 {
		t.Errorf("Load().Yours has %d merge requests with marks %v, want 1 without a mark", got, marks.marks)
	}
}

func TestSnoozeEndsWithAConflictAfterACheck(t *testing.T) {
	mergeRequest := ready()
	mergeRequest.ID = 1
	source := &sourceStub{open: Open{
		Viewer:   viewer,
		Authored: []MergeRequest{mergeRequest},
	}}
	desk := NewDesk(source, &markStoreStub{})
	if err := desk.Snooze(t.Context(), 1, load(t, desk).Yours[0].Revision); err != nil {
		t.Fatalf("Snooze() error = %v", err)
	}

	source.open.Authored[0].MergeStatus = MergeStatusChecking
	if got := len(load(t, desk).Snoozed); got != 1 {
		t.Errorf("Load().Snoozed has %d merge requests during the check, want 1", got)
	}
	source.open.Authored[0].MergeStatus = MergeStatusConflicts

	if got := len(load(t, desk).Yours); got != 1 {
		t.Errorf("Load().Yours has %d merge requests after the conflict, want 1", got)
	}
}

func TestLoadKeepsWhatTheViewerDoesMeanwhile(t *testing.T) {
	mergeRequest := ready()
	mergeRequest.ID = 1
	snooze := func(value string) Mark {
		return Mark{
			MergeRequestID: 1,
			Kind:           MarkKindSnoozed,
			Value:          value,
		}
	}
	tests := []struct {
		name string
		// marked is the value of the snooze when the load begins.
		marked    string
		meanwhile []Mark
	}{
		{
			name:      "snoozed again after it changed",
			marked:    "older",
			meanwhile: []Mark{snooze("newer")},
		},
		{
			name:   "woken up after a check",
			marked: revisionOf(mergeRequest, StepAwaitCheck),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &busyStoreStub{
				markStoreStub: markStoreStub{marks: []Mark{snooze(test.marked)}},
				meanwhile:     test.meanwhile,
			}

			load(t, NewDesk(&sourceStub{open: Open{
				Viewer:   viewer,
				Authored: []MergeRequest{mergeRequest},
			}}, store))

			if !slices.Equal(store.marks, test.meanwhile) {
				t.Errorf("marks after Load() = %v, want %v", store.marks, test.meanwhile)
			}
		})
	}
}

func TestWakeEndsASnooze(t *testing.T) {
	mergeRequest := ready()
	mergeRequest.ID = 1
	desk := NewDesk(&sourceStub{open: Open{
		Viewer:   viewer,
		Authored: []MergeRequest{mergeRequest},
	}}, &markStoreStub{})
	if err := desk.Snooze(t.Context(), 1, load(t, desk).Yours[0].Revision); err != nil {
		t.Fatalf("Snooze() error = %v", err)
	}

	if err := desk.Wake(t.Context(), 1); err != nil {
		t.Fatalf("Wake() error = %v", err)
	}

	if got := len(load(t, desk).Yours); got != 1 {
		t.Errorf("Load().Yours has %d merge requests, want 1", got)
	}
}

func TestSelfReviewHoldsForTheCommitThatWasReviewed(t *testing.T) {
	own, foreign := ready(), ready()
	own.ID, own.HeadSHA = 1, "abc"
	foreign.ID, foreign.HeadSHA, foreign.Author = 2, "abc", other
	source := &sourceStub{open: Open{
		Viewer:          viewer,
		Authored:        []MergeRequest{own},
		ReviewRequested: []MergeRequest{foreign},
	}}
	desk := NewDesk(source, &markStoreStub{})
	isSelfReviewed := func() map[int64]bool {
		queue := load(t, desk)
		marked := map[int64]bool{}
		for _, item := range append(queue.Yours, queue.Waiting...) {
			marked[item.ID] = item.IsSelfReviewed
		}
		return marked
	}

	for _, id := range []int64{1, 2} {
		if err := desk.MarkSelfReviewed(t.Context(), id, "abc"); err != nil {
			t.Fatalf("MarkSelfReviewed() error = %v", err)
		}
	}
	if got, want := isSelfReviewed(), map[int64]bool{1: true, 2: false}; !reflect.DeepEqual(got, want) {
		t.Errorf("self-reviewed = %v, want %v", got, want)
	}

	source.open.Authored[0].HeadSHA = "def"
	if isSelfReviewed()[1] {
		t.Error("self-reviewed after another commit, want it to end")
	}

	source.open.Authored[0].HeadSHA = "abc"
	if err := desk.UnmarkSelfReviewed(t.Context(), 1); err != nil {
		t.Fatalf("UnmarkSelfReviewed() error = %v", err)
	}
	if isSelfReviewed()[1] {
		t.Error("self-reviewed after the mark was taken away")
	}
}

func TestFollowedMergeRequestsShowWithoutAskingForWork(t *testing.T) {
	of := func(id int64, state State) MergeRequest {
		return MergeRequest{ID: id, Project: string(state), Author: other, State: state, HasConflicts: true}
	}
	own := ready()
	own.ID, own.Project = 4, "own"
	source := &sourceStub{
		open: Open{
			Viewer:   viewer,
			Authored: []MergeRequest{own},
		},
		byLink: map[string]MergeRequest{
			"open":   of(1, StateOpen),
			"merged": of(2, StateMerged),
			"closed": of(3, StateClosed),
			"own":    own,
		},
	}
	desk := NewDesk(source, &markStoreStub{})
	for _, link := range []string{"open", "merged", "closed", "own"} {
		if err := desk.Follow(t.Context(), link); err != nil {
			t.Fatalf("Follow(%q) error = %v", link, err)
		}
	}

	queue := load(t, desk)

	if got, want := projects(queue.Yours), []string{"own"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Load().Yours = %v, want %v", got, want)
	}
	if got, want := projects(queue.Waiting), []string{"OPEN"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Load().Waiting = %v, want %v", got, want)
	}
	if got, want := projects(queue.Finished), []string{"MERGED", "CLOSED"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Load().Finished = %v, want %v", got, want)
	}
	if queue.Waiting[0].Role != RoleFollower || queue.Waiting[0].Step != StepAwaitOthers {
		t.Errorf("Load().Waiting[0] = %v %v, want a follower who waits", queue.Waiting[0].Role, queue.Waiting[0].Step)
	}

	if err := desk.Unfollow(t.Context(), 1); err != nil {
		t.Fatalf("Unfollow() error = %v", err)
	}
	if got := load(t, desk).Waiting; len(got) != 0 {
		t.Errorf("Load().Waiting = %v after Unfollow(), want none", projects(got))
	}
}

func TestFollowRefusesAnUnknownMergeRequest(t *testing.T) {
	marks := &markStoreStub{}

	err := NewDesk(&sourceStub{}, marks).Follow(t.Context(), "unknown")

	if !errors.Is(err, ErrNotFound) || len(marks.marks) != 0 {
		t.Errorf("Follow() error = %v with marks %v, want %v and no mark", err, marks.marks, ErrNotFound)
	}
}

func TestLoadReturnsTheErrorOfTheMarks(t *testing.T) {
	broken := errors.New("broken")
	if _, err := NewDesk(&sourceStub{}, &markStoreStub{err: broken}).Load(t.Context()); !errors.Is(err, broken) {
		t.Errorf("Load() error = %v, want %v", err, broken)
	}
}
