package review

import (
	"cmp"
	"context"
	"slices"
)

// Source reads merge requests from GitLab.
type Source interface {
	// FetchOpen returns the open merge requests of the viewer.
	FetchOpen(ctx context.Context) (Open, error)
	// FetchByID returns the merge requests that still exist, in any state.
	FetchByID(ctx context.Context, ids []int64) ([]MergeRequest, error)
	// FindID returns the ID of the merge request at a link that a person pasted.
	FindID(ctx context.Context, link string) (int64, error)
}

// Open is every open merge request that the viewer wrote or was asked to review.
// One that the viewer reviews themself stands in both lists.
type Open struct {
	// Viewer is the username of the owner of the token.
	Viewer          string
	Authored        []MergeRequest
	ReviewRequested []MergeRequest
}

// Queue is the merge requests of a viewer by whom they wait for.
type Queue struct {
	// Yours wait for the viewer, the most pressing step first.
	Yours   []Item
	Waiting []Item
	Drafts  []Item
	// Snoozed are hidden until something changes.
	Snoozed []Item
	// Finished are followed ones that were merged or closed.
	Finished []Item
}

// Item is a merge request in a queue.
type Item struct {
	MergeRequest
	Role Role
	Step Step
	// Base is the open merge request in the queue whose branch this one is to be
	// merged into. It is nil for one that is not stacked on another.
	Base *MergeRequest
	// Revision is another one after every change that ends a snooze.
	Revision  string
	IsSnoozed bool
	// IsSelfReviewed tells that the viewer read their own latest commit through.
	IsSelfReviewed bool
	IsFollowed     bool
}

// Desk is where a viewer sees what waits for them.
type Desk struct {
	source Source
	marks  MarkStore
}

// NewDesk returns the desk of the viewer whom source reads for.
func NewDesk(source Source, marks MarkStore) *Desk {
	return &Desk{
		source: source,
		marks:  marks,
	}
}

// Load reads the merge requests and sorts them by whom they wait for.
func (d *Desk) Load(ctx context.Context) (Queue, error) {
	marks, err := d.marks.List(ctx)
	if err != nil {
		return Queue{}, err
	}
	open, err := d.source.FetchOpen(ctx)
	if err != nil {
		return Queue{}, err
	}
	followed, err := d.fetchFollowed(ctx, marks, open)
	if err != nil {
		return Queue{}, err
	}
	items := listItems(open, followed, newMarkIndex(marks))
	if err := d.settleSnoozes(ctx, marks, items); err != nil {
		return Queue{}, err
	}
	linkStacks(items)
	return newQueue(items), nil
}

// newQueue sorts items into the groups. Within a step the oldest comes first.
func newQueue(items []Item) Queue {
	var queue Queue
	for _, item := range items {
		switch {
		case item.State != StateOpen:
			queue.Finished = append(queue.Finished, item)
		case item.IsSnoozed:
			queue.Snoozed = append(queue.Snoozed, item)
		case item.Step == StepFinishDraft:
			queue.Drafts = append(queue.Drafts, item)
		case slices.Contains(viewerSteps, item.Step):
			queue.Yours = append(queue.Yours, item)
		default:
			queue.Waiting = append(queue.Waiting, item)
		}
	}
	slices.SortStableFunc(queue.Yours, func(a, b Item) int {
		return cmp.Compare(slices.Index(viewerSteps, a.Step), slices.Index(viewerSteps, b.Step))
	})
	for _, group := range []*[]Item{&queue.Yours, &queue.Waiting, &queue.Drafts, &queue.Snoozed} {
		*group = gatherStacks(*group, items)
	}
	return queue
}

// fetchFollowed reads the followed merge requests that open does not hold.
func (d *Desk) fetchFollowed(ctx context.Context, marks []Mark, open Open) ([]MergeRequest, error) {
	known := map[int64]bool{}
	for _, mergeRequest := range slices.Concat(open.Authored, open.ReviewRequested) {
		known[mergeRequest.ID] = true
	}
	var missing []int64
	for _, mark := range marks {
		if mark.Kind == MarkKindFollowed && !known[mark.MergeRequestID] {
			missing = append(missing, mark.MergeRequestID)
		}
	}
	if len(missing) == 0 {
		return nil, nil
	}
	return d.source.FetchByID(ctx, missing)
}

// listItems gives each merge request once, the oldest first. The role of an
// author wins, because only an author can move the merge request on.
func listItems(open Open, followed []MergeRequest, marks markIndex) []Item {
	var items []Item
	seen := map[int64]bool{}
	add := func(mergeRequests []MergeRequest, role Role) {
		for _, mergeRequest := range mergeRequests {
			if seen[mergeRequest.ID] {
				continue
			}
			seen[mergeRequest.ID] = true
			step := nextStep(mergeRequest, role, open.Viewer)
			items = append(items, Item{
				MergeRequest:   mergeRequest,
				Role:           role,
				Step:           step,
				Revision:       revisionOf(mergeRequest, step),
				IsSnoozed:      marks.isSnoozed(mergeRequest, step),
				IsSelfReviewed: role == RoleAuthor && marks.holds(mergeRequest.ID, MarkKindSelfReviewed, mergeRequest.HeadSHA),
				IsFollowed:     marks.holds(mergeRequest.ID, MarkKindFollowed, ""),
			})
		}
	}
	add(open.Authored, RoleAuthor)
	add(open.ReviewRequested, RoleReviewer)
	add(followed, RoleFollower)
	slices.SortStableFunc(items, func(a, b Item) int { return a.CreatedAt.Compare(b.CreatedAt) })
	return items
}
