package review

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	// ErrNotFound tells that GitLab shows the owner of the token no such merge
	// request.
	ErrNotFound = errors.New("merge request not found")
	// ErrLinkInvalid tells that a link does not lead to a merge request of the
	// GitLab that the app reads.
	ErrLinkInvalid = errors.New("not a link to a merge request")
)

// MarkStore keeps what a viewer noted about merge requests.
type MarkStore interface {
	// List returns every mark, sorted by merge request.
	List(ctx context.Context) ([]Mark, error)
	// Save adds a mark, or replaces the one of the same kind.
	Save(ctx context.Context, mark Mark) error
	// Delete removes a mark. It is no error when there is none.
	Delete(ctx context.Context, mergeRequestID int64, kind MarkKind) error
	// DeleteExact removes a mark unless its value was replaced since.
	DeleteExact(ctx context.Context, mark Mark) error
	// ReplaceExact gives a mark another value unless it was replaced since.
	ReplaceExact(ctx context.Context, mark Mark, value string) error
}

// Mark is a note of the viewer that GitLab knows nothing about.
type Mark struct {
	MergeRequestID int64
	Kind           MarkKind
	// Value is what the merge request looked like at that time. The mark counts
	// only while that stays the same. A followed merge request has none.
	Value string
}

// MarkKind tells what a mark is for. Its values are stored.
type MarkKind string

// The kinds of marks.
const (
	// MarkKindSnoozed holds the Revision that the viewer does not want to see.
	MarkKindSnoozed MarkKind = "SNOOZED"
	// MarkKindSelfReviewed holds the commit that the author read through.
	MarkKindSelfReviewed MarkKind = "SELF_REVIEWED"
	// MarkKindFollowed is on a merge request that the viewer wants to watch.
	MarkKindFollowed MarkKind = "FOLLOWED"
)

// Snooze hides a merge request until its revision is another one.
func (d *Desk) Snooze(ctx context.Context, mergeRequestID int64, revision string) error {
	return d.marks.Save(ctx, Mark{
		MergeRequestID: mergeRequestID,
		Kind:           MarkKindSnoozed,
		Value:          revision,
	})
}

// Wake ends a snooze.
func (d *Desk) Wake(ctx context.Context, mergeRequestID int64) error {
	return d.marks.Delete(ctx, mergeRequestID, MarkKindSnoozed)
}

// MarkSelfReviewed notes that the viewer read their own merge request through up
// to a commit.
func (d *Desk) MarkSelfReviewed(ctx context.Context, mergeRequestID int64, headSHA string) error {
	return d.marks.Save(ctx, Mark{
		MergeRequestID: mergeRequestID,
		Kind:           MarkKindSelfReviewed,
		Value:          headSHA,
	})
}

// UnmarkSelfReviewed takes the note of MarkSelfReviewed back.
func (d *Desk) UnmarkSelfReviewed(ctx context.Context, mergeRequestID int64) error {
	return d.marks.Delete(ctx, mergeRequestID, MarkKindSelfReviewed)
}

// Follow adds the merge request at a link to the queue.
func (d *Desk) Follow(ctx context.Context, link string) error {
	id, err := d.source.FindID(ctx, link)
	if err != nil {
		return err
	}
	return d.marks.Save(ctx, Mark{
		MergeRequestID: id,
		Kind:           MarkKindFollowed,
	})
}

// Unfollow takes a merge request out of the queue again, unless the viewer has a
// part in it.
func (d *Desk) Unfollow(ctx context.Context, mergeRequestID int64) error {
	return d.marks.Delete(ctx, mergeRequestID, MarkKindFollowed)
}

// settleSnoozes removes the snoozes of items that changed, so that none comes back
// when an item looks as it did before. A snooze that was made during a check gets the
// step that the check led to, so that a later step ends it.
func (d *Desk) settleSnoozes(ctx context.Context, marks []Mark, items []Item) error {
	byID := map[int64]Item{}
	for _, item := range items {
		byID[item.ID] = item
	}
	for _, mark := range marks {
		item, ok := byID[mark.MergeRequestID]
		if !ok || mark.Kind != MarkKindSnoozed {
			continue
		}
		var err error
		switch {
		case !item.IsSnoozed:
			err = d.marks.DeleteExact(ctx, mark)
		case item.Step != StepAwaitCheck && mark.Value != item.Revision:
			err = d.marks.ReplaceExact(ctx, mark, item.Revision)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// markIndex finds the value of a mark.
type markIndex map[markKey]string

type markKey struct {
	mergeRequestID int64
	kind           MarkKind
}

func newMarkIndex(marks []Mark) markIndex {
	index := markIndex{}
	for _, mark := range marks {
		index[markKey{mark.MergeRequestID, mark.Kind}] = mark.Value
	}
	return index
}

// holds reports whether there is a mark and it was made for value.
func (i markIndex) holds(mergeRequestID int64, kind MarkKind, value string) bool {
	marked, ok := i[markKey{mergeRequestID, kind}]
	return ok && marked == value
}

// isSnoozed reports whether a merge request is as it was when it was snoozed. That
// GitLab starts or ends a check is no change by itself.
func (i markIndex) isSnoozed(mergeRequest MergeRequest, step Step) bool {
	marked, ok := i[markKey{mergeRequest.ID, MarkKindSnoozed}]
	if !ok {
		return false
	}
	if step == StepAwaitCheck {
		return strings.HasPrefix(marked, activityOf(mergeRequest))
	}
	return marked == revisionOf(mergeRequest, step) || marked == revisionOf(mergeRequest, StepAwaitCheck)
}

// revisionOf changes with every activity on a merge request and with its next
// step. A conflict, for example, can appear without any activity.
func revisionOf(mergeRequest MergeRequest, step Step) string {
	return activityOf(mergeRequest) + string(step)
}

func activityOf(mergeRequest MergeRequest) string {
	return mergeRequest.UpdatedAt.UTC().Format(time.RFC3339Nano) + " "
}
