package review

import (
	"reflect"
	"testing"
	"time"
)

// branched returns a merge request that is ready, of the project shop/api.
func branched(iid int, source, target string, change func(*MergeRequest)) MergeRequest {
	mergeRequest := ready()
	mergeRequest.ID, mergeRequest.IID, mergeRequest.Project = int64(iid), iid, "shop/api"
	mergeRequest.SourceBranch, mergeRequest.TargetBranch = source, target
	mergeRequest.CreatedAt = time.Date(2026, 3, iid, 9, 0, 0, 0, time.UTC)
	change(&mergeRequest)
	return mergeRequest
}

func unchanged(*MergeRequest) {}

// stacks lists the number of each item and of the one below it.
func stacks(items []Item) [][2]int {
	var pairs [][2]int
	for _, item := range items {
		pair := [2]int{item.IID}
		if item.Base != nil {
			pair[1] = item.Base.IID
		}
		pairs = append(pairs, pair)
	}
	return pairs
}

func TestLoadKeepsStacksTogether(t *testing.T) {
	conflict := func(m *MergeRequest) { m.HasConflicts = true }
	tests := []struct {
		name     string
		authored []MergeRequest
		want     [][2]int
	}{
		{
			name: "from the base up, where the most pressing one is",
			authored: []MergeRequest{
				branched(1, "alone", "main", unchanged),
				branched(2, "top", "middle", conflict),
				branched(3, "middle", "base", unchanged),
				branched(4, "base", "main", unchanged),
			},
			want: [][2]int{{4, 0}, {3, 4}, {2, 3}, {1, 0}},
		},
		{
			name: "around a member of another group",
			authored: []MergeRequest{
				branched(1, "base", "main", unchanged),
				branched(2, "middle", "base", func(m *MergeRequest) { m.Pipeline = PipelineRunning }),
				branched(3, "top", "middle", conflict),
				branched(4, "alone", "main", func(m *MergeRequest) { m.Pipeline = PipelineFailed }),
			},
			want: [][2]int{{1, 0}, {3, 2}, {4, 0}},
		},
		{
			name: "two on the same base",
			authored: []MergeRequest{
				branched(1, "base", "main", unchanged),
				branched(2, "alone", "main", unchanged),
				branched(3, "left", "base", unchanged),
				branched(4, "right", "base", unchanged),
			},
			want: [][2]int{{1, 0}, {3, 1}, {4, 1}, {2, 0}},
		},
		{
			name: "branches that lead to each other",
			authored: []MergeRequest{
				branched(1, "a", "b", unchanged),
				branched(2, "b", "a", unchanged),
			},
			want: [][2]int{{2, 1}, {1, 2}},
		},
		{
			name: "same branch name in another project or in a fork",
			authored: []MergeRequest{
				branched(1, "base", "main", func(m *MergeRequest) { m.Project = "shop/web" }),
				branched(2, "base", "main", func(m *MergeRequest) { m.IsFromFork = true }),
				branched(3, "top", "base", unchanged),
			},
			want: [][2]int{{1, 0}, {2, 0}, {3, 0}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			queue := load(t, NewDesk(&sourceStub{open: Open{
				Viewer:   viewer,
				Authored: test.authored,
			}}, &markStoreStub{}))

			if got := stacks(queue.Yours); !reflect.DeepEqual(got, test.want) {
				t.Errorf("Load().Yours = %v, want %v", got, test.want)
			}
		})
	}
}

func TestLoadNamesTheBaseInAnotherGroup(t *testing.T) {
	queue := load(t, NewDesk(&sourceStub{open: Open{
		Viewer: viewer,
		Authored: []MergeRequest{
			branched(1, "base", "main", func(m *MergeRequest) { m.Pipeline = PipelineRunning }),
			branched(2, "top", "base", unchanged),
		},
	}}, &markStoreStub{}))

	if got, want := stacks(queue.Yours), [][2]int{{2, 1}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Load().Yours = %v, want %v", got, want)
	}
}

func TestLoadStacksNothingOnAFinishedMergeRequest(t *testing.T) {
	merged := branched(1, "base", "main", func(m *MergeRequest) { m.State = StateMerged })
	desk := NewDesk(&sourceStub{
		open: Open{
			Viewer:   viewer,
			Authored: []MergeRequest{branched(2, "top", "base", unchanged)},
		},
		byLink: map[string]MergeRequest{"merged": merged},
	}, &markStoreStub{marks: []Mark{{MergeRequestID: 1, Kind: MarkKindFollowed}}})

	if got, want := stacks(load(t, desk).Yours), [][2]int{{2, 0}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Load().Yours = %v, want %v", got, want)
	}
}
