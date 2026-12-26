package delivery

import (
	"context"
	"errors"
	"iter"
	"reflect"
	"testing"
	"testing/synctest"
	"time"
)

var errBroken = errors.New("broken")

var morning = time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)

// commit returns one that mint wrote and committed some hours after morning.
func commit(writtenAfter, committedAfter int) Commit {
	return Commit{
		AuthorEmail: "mint@example.com",
		AuthoredAt:  morning.Add(time.Duration(writtenAfter) * time.Hour),
		CommittedAt: morning.Add(time.Duration(committedAfter) * time.Hour),
	}
}

type sourceStub struct {
	changes []Change
	// branches are the commits of a branch by project and name.
	branches map[string][]Commit
	err      error
	// slow is a branch that GitLab never answers about, and broken one that it
	// cannot read.
	slow   string
	broken string
	asked  []string
	read   int
}

func (s *sourceStub) FetchChanges(context.Context) ([]Change, error) { return s.changes, s.err }

func (s *sourceStub) BranchCommits(ctx context.Context, project, branch string, since time.Time) iter.Seq2[Commit, error] {
	name := project + " " + branch
	s.asked = append(s.asked, name+" "+since.Format("15:04"))
	return func(yield func(Commit, error) bool) {
		if name == s.slow {
			<-ctx.Done()
			yield(Commit{}, ctx.Err())
			return
		}
		if name == s.broken {
			yield(Commit{}, errBroken)
			return
		}
		commits, ok := s.branches[name]
		if !ok {
			yield(Commit{}, ErrBranchNotFound)
			return
		}
		for _, commit := range commits {
			s.read++
			if !yield(commit, nil) {
				return
			}
		}
	}
}

func report(t *testing.T, source *sourceStub, branches ...string) []Delivery {
	t.Helper()
	deliveries, err := NewReporter(source, branches).Report(t.Context())
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	return deliveries
}

func TestReportComparesTheCommitsWithTheBranch(t *testing.T) {
	inOtherZone := commit(1, 5)
	inOtherZone.AuthoredAt = inOtherZone.AuthoredAt.In(time.FixedZone("", 7*60*60))
	byOther := commit(1, 5)
	byOther.AuthorEmail = "ton@example.com"
	tests := []struct {
		name    string
		commits []Commit
		branch  []Commit
		want    State
	}{
		{name: "merged as it is", commits: []Commit{commit(1, 1)}, branch: []Commit{commit(1, 1)}, want: StateCurrent},
		{name: "picked later", commits: []Commit{commit(1, 1)}, branch: []Commit{inOtherZone}, want: StateCurrent},
		{name: "changed after the pick", commits: []Commit{commit(1, 6)}, branch: []Commit{commit(1, 5)}, want: StateOutdated},
		{name: "picked again after a change", commits: []Commit{commit(1, 6)}, branch: []Commit{commit(1, 7), commit(1, 5)}, want: StateCurrent},
		{name: "only the first commit is there", commits: []Commit{commit(1, 1), commit(2, 2)}, branch: []Commit{commit(1, 5)}, want: StateOutdated},
		{name: "nothing is there", commits: []Commit{commit(1, 1)}, branch: []Commit{commit(3, 3)}, want: StateMissing},
		{name: "somebody else wrote at the same time", commits: []Commit{commit(1, 1)}, branch: []Commit{byOther}, want: StateMissing},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := report(t, &sourceStub{
				changes:  []Change{{MergeRequestID: 1, Project: "shop/api", Commits: test.commits}},
				branches: map[string][]Commit{"shop/api beta": test.branch},
			}, "beta")

			want := []Delivery{{MergeRequestID: 1, Branches: []Branch{{Name: "beta", State: test.want}}}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Report() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestReportReadsEachBranchOfAProjectOnce(t *testing.T) {
	source := &sourceStub{
		changes: []Change{
			{MergeRequestID: 1, Project: "shop/api", Commits: []Commit{commit(4, 4)}},
			{MergeRequestID: 2, Project: "shop/web", Commits: []Commit{commit(1, 1)}},
			{MergeRequestID: 3, Project: "shop/api", Commits: []Commit{commit(2, 2)}},
			{MergeRequestID: 4, Project: "shop/api"},
		},
		branches: map[string][]Commit{
			"shop/api beta": {commit(4, 4), commit(2, 2), commit(0, 0)},
			"shop/api dev":  {},
			"shop/web dev":  {commit(1, 1)},
		},
	}

	got := report(t, source, "beta", "dev")

	want := []Delivery{
		{MergeRequestID: 1, Branches: []Branch{{Name: "beta", State: StateCurrent}, {Name: "dev", State: StateMissing}}},
		{MergeRequestID: 3, Branches: []Branch{{Name: "beta", State: StateCurrent}, {Name: "dev", State: StateMissing}}},
		// The project has no branch with the name beta.
		{MergeRequestID: 2, Branches: []Branch{{Name: "dev", State: StateCurrent}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Report() = %+v, want %+v", got, want)
	}
	if want := []string{"shop/api beta 11:00", "shop/api dev 11:00", "shop/web beta 10:00", "shop/web dev 10:00"}; !reflect.DeepEqual(source.asked, want) {
		t.Errorf("asked for %q, want %q", source.asked, want)
	}
	if source.read != 3 {
		t.Errorf("read %d commits, want 3, because it stops when it found all", source.read)
	}
}

func TestReportDoesNotGuessBeyondItsReach(t *testing.T) {
	// The newest commit comes first, and the oldest one that is read is from hour 100.
	branch := make([]Commit, maxBranchCommits+1)
	for i := range branch {
		hour := 100 + maxBranchCommits - 1 - i
		branch[i] = commit(hour, hour)
	}
	tests := []struct {
		name    string
		commits []Commit
		want    State
	}{
		{name: "older than what was read", commits: []Commit{commit(1, 1)}, want: StateUnknown},
		{name: "one found, one older", commits: []Commit{commit(1, 1), commit(100, 100)}, want: StateUnknown},
		{name: "a changed one found, one older", commits: []Commit{commit(1, 1), commit(100, 200)}, want: StateOutdated},
		{name: "newer than what was read", commits: []Commit{commit(5000, 5000)}, want: StateMissing},
		{name: "found", commits: []Commit{commit(100, 100)}, want: StateCurrent},
	}
	source := &sourceStub{branches: map[string][]Commit{"shop/api beta": branch}}
	for i, test := range tests {
		source.changes = append(source.changes, Change{
			MergeRequestID: int64(i),
			Project:        "shop/api",
			Commits:        test.commits,
		})
	}

	got := report(t, source, "beta")

	if source.read != maxBranchCommits {
		t.Errorf("read %d commits, want %d", source.read, maxBranchCommits)
	}
	for i, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if state := got[i].Branches[0].State; state != test.want {
				t.Errorf("state = %s, want %s", state, test.want)
			}
		})
	}
}

func TestReportDoesNotCallAPartOfAMergeRequestCurrent(t *testing.T) {
	tests := []struct {
		name   string
		branch []Commit
		want   State
	}{
		{name: "the known commits are there", branch: []Commit{commit(1, 1)}, want: StateUnknown},
		{name: "an older version is there", branch: []Commit{commit(1, 0)}, want: StateOutdated},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := report(t, &sourceStub{
				changes: []Change{{
					MergeRequestID: 1,
					Project:        "shop/api",
					Commits:        []Commit{commit(1, 1)},
					HasMoreCommits: true,
				}},
				branches: map[string][]Commit{"shop/api beta": test.branch},
			}, "beta")

			if state := got[0].Branches[0].State; state != test.want {
				t.Errorf("state = %s, want %s", state, test.want)
			}
		})
	}
}

func TestReportAsksNothingWithoutBranches(t *testing.T) {
	if got := report(t, &sourceStub{err: errors.New("asked")}); len(got) != 0 {
		t.Errorf("Report() = %+v, want nothing", got)
	}
}

func TestReportReturnsTheErrorOfTheSource(t *testing.T) {
	change := Change{
		MergeRequestID: 1,
		Project:        "shop/api",
		Commits:        []Commit{commit(1, 1)},
	}
	tests := []struct {
		name   string
		source *sourceStub
	}{
		{name: "no merge requests", source: &sourceStub{err: errBroken}},
		{name: "no branch at all", source: &sourceStub{changes: []Change{change}, broken: "shop/api beta"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewReporter(test.source, []string{"beta"}).Report(t.Context()); !errors.Is(err, errBroken) {
				t.Errorf("Report() error = %v, want %v", err, errBroken)
			}
		})
	}
}

func TestReportKeepsWhatItFoundWhenABranchFails(t *testing.T) {
	tests := []struct {
		name   string
		source sourceStub
	}{
		{name: "it cannot be read", source: sourceStub{broken: "shop/api beta"}},
		{name: "it takes too long", source: sourceStub{slow: "shop/api beta"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				source := &test.source
				source.changes = []Change{
					{MergeRequestID: 2, Project: "shop/web", Commits: []Commit{commit(1, 1)}},
					{MergeRequestID: 1, Project: "shop/api", Commits: []Commit{commit(1, 1)}},
				}
				source.branches = map[string][]Commit{"shop/web beta": {commit(1, 1)}}

				got := report(t, source, "beta")

				want := []Delivery{
					{MergeRequestID: 2, Branches: []Branch{{Name: "beta", State: StateCurrent}}},
					{MergeRequestID: 1, Branches: []Branch{{Name: "beta", State: StateUnknown}}},
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("Report() = %+v, want %+v", got, want)
				}
			})
		})
	}
}

func TestReportEndsWithItsCaller(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	source := &sourceStub{
		changes: []Change{
			{MergeRequestID: 2, Project: "shop/web", Commits: []Commit{commit(1, 1)}},
			{MergeRequestID: 1, Project: "shop/api", Commits: []Commit{commit(1, 1)}},
		},
		branches: map[string][]Commit{"shop/web beta": {commit(1, 1)}},
		slow:     "shop/api beta",
	}

	if got, err := NewReporter(source, []string{"beta"}).Report(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("Report() = %+v, %v, want the error %v", got, err, context.Canceled)
	}
}
