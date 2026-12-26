// Package delivery tells whether the commits of open merge requests are on
// branches that a team deploys from, such as one for a test environment.
package delivery

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"time"
)

// ErrBranchNotFound tells that a project has no branch with a name.
var ErrBranchNotFound = errors.New("branch not found")

// answerTimeout is how long a report may take. The branches that are left by then
// stay unknown. It has to be shorter than the client waits.
const answerTimeout = time.Minute

// maxBranchCommits is how far back a branch is read. A busy one would otherwise
// take GitLab minutes.
const maxBranchCommits = 1000

// Source reads commits from GitLab.
type Source interface {
	// FetchChanges returns the open merge requests that the viewer wrote.
	FetchChanges(ctx context.Context) ([]Change, error)
	// BranchCommits yields the commits of a branch since a time, the newest first.
	// It ends with ErrBranchNotFound when the viewer can see no such branch.
	BranchCommits(ctx context.Context, project, branch string, since time.Time) iter.Seq2[Commit, error]
}

// Change is what a merge request brings along.
type Change struct {
	MergeRequestID int64
	Project        string
	// Commits leaves the ones out that only merge another branch.
	Commits []Commit
	// HasMoreCommits tells that Commits are not all of them.
	HasMoreCommits bool
}

// Commit is known by who wrote it and when, because both stay the same when it is
// picked onto another branch. Its ID does not. Two that a person wrote in the same
// second count as one.
type Commit struct {
	AuthorEmail string
	AuthoredAt  time.Time
	// CommittedAt is when this version came about, as by an amend or a pick.
	CommittedAt time.Time
}

// origin finds the versions of the same commit.
type origin struct {
	authorEmail string
	authoredAt  int64
}

func (c Commit) origin() origin { return origin{c.AuthorEmail, c.AuthoredAt.Unix()} }

// Delivery tells on which watched branches a merge request is.
type Delivery struct {
	MergeRequestID int64
	// Branches leaves the ones out that the project does not have.
	Branches []Branch
}

// Branch is a watched branch as seen from a merge request.
type Branch struct {
	Name  string
	State State
}

// State tells how much of a merge request is on a branch.
type State string

// The states of a branch.
const (
	// StateCurrent is for a branch that got every commit. One that was reverted there
	// later still counts.
	StateCurrent State = "CURRENT"
	// StateOutdated is for a branch with only some of the commits, or with one from
	// before it was changed.
	StateOutdated State = "OUTDATED"
	StateMissing  State = "MISSING"
	// StateUnknown is for a branch or a merge request with too many commits to read
	// them all, and for a branch that could not be read.
	StateUnknown State = "UNKNOWN"
)

// Reporter compares merge requests with the watched branches.
type Reporter struct {
	source   Source
	branches []string
}

// NewReporter returns a reporter about branches.
func NewReporter(source Source, branches []string) *Reporter {
	return &Reporter{
		source:   source,
		branches: branches,
	}
}

// Report compares every open merge request of the viewer that has commits. When only
// some branches can be read, the others are unknown.
func (r *Reporter) Report(ctx context.Context) ([]Delivery, error) {
	if len(r.branches) == 0 {
		return nil, nil
	}
	limited, cancel := context.WithTimeout(ctx, answerTimeout)
	defer cancel()
	changes, err := r.source.FetchChanges(limited)
	if err != nil {
		return nil, err
	}
	projects := groupByProject(changes)
	var deliveries []Delivery
	var problems []error
	for _, project := range projects {
		found, unread := r.compare(limited, project)
		deliveries = append(deliveries, found...)
		problems = append(problems, unread...)
	}
	if len(problems) == 0 {
		return deliveries, nil
	}
	// Nobody waits any more, so the branches had no problem of their own.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	problem := errors.Join(problems...)
	if len(problems) == len(projects)*len(r.branches) {
		return nil, problem
	}
	slog.WarnContext(ctx, "some watched branches could not be read", "error", problem)
	return deliveries, nil
}

// groupByProject keeps the order in which the projects and their changes appear. It
// leaves out changes without commits, so no group is empty.
func groupByProject(changes []Change) [][]Change {
	var groups [][]Change
	position := map[string]int{}
	for _, change := range changes {
		if len(change.Commits) == 0 {
			continue
		}
		i, ok := position[change.Project]
		if !ok {
			i = len(groups)
			position[change.Project] = i
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], change)
	}
	return groups
}

// compare compares changes of one project with every branch. The problems are of the
// branches that could not be read.
func (r *Reporter) compare(ctx context.Context, changes []Change) (deliveries []Delivery, problems []error) {
	deliveries = make([]Delivery, len(changes))
	for i, change := range changes {
		deliveries[i].MergeRequestID = change.MergeRequestID
	}
	for _, name := range r.branches {
		branch, err := r.search(ctx, name, changes)
		if errors.Is(err, ErrBranchNotFound) {
			continue
		}
		if err != nil {
			problems = append(problems, fmt.Errorf("read the branch %s of %s: %w", name, changes[0].Project, err))
		}
		for i, change := range changes {
			state := StateUnknown
			if err == nil {
				state = branch.stateOf(change)
			}
			deliveries[i].Branches = append(deliveries[i].Branches, Branch{
				Name:  name,
				State: state,
			})
		}
	}
	return deliveries, problems
}

// searched is what a branch was found to hold.
type searched struct {
	// committedAt is when the newest version of each commit on the branch came about.
	committedAt map[origin]time.Time
	// unreadBefore is when the last commit within reach was committed. It is zero
	// when nothing older was left out.
	unreadBefore time.Time
}

// search looks for the commits of changes on a branch until it has them all.
func (r *Reporter) search(ctx context.Context, branch string, changes []Change) (searched, error) {
	wanted := map[origin]bool{}
	// Every change from groupByProject has a commit.
	since := changes[0].Commits[0].AuthoredAt
	for _, change := range changes {
		for _, commit := range change.Commits {
			wanted[commit.origin()] = true
			if commit.AuthoredAt.Before(since) {
				since = commit.AuthoredAt
			}
		}
	}
	result := searched{committedAt: map[origin]time.Time{}}
	count := 0
	for commit, err := range r.source.BranchCommits(ctx, changes[0].Project, branch, since) {
		if err != nil {
			return searched{}, err
		}
		if origin := commit.origin(); wanted[origin] {
			delete(wanted, origin)
			result.committedAt[origin] = commit.CommittedAt
		}
		if len(wanted) == 0 {
			break
		}
		count++
		if count == maxBranchCommits {
			result.unreadBefore = commit.CommittedAt
			break
		}
	}
	return result, nil
}

func (s searched) stateOf(change Change) State {
	isPresent, isOutdated, isMissing, isUnknown := false, false, false, change.HasMoreCommits
	for _, commit := range change.Commits {
		committedAt, ok := s.committedAt[commit.origin()]
		switch {
		case ok:
			isPresent = true
			isOutdated = isOutdated || committedAt.Before(commit.CommittedAt)
		case !commit.AuthoredAt.After(s.unreadBefore):
			isUnknown = true
		default:
			// It would be on the branch since it was written at the earliest.
			isMissing = true
		}
	}
	switch {
	case isOutdated || isPresent && isMissing:
		return StateOutdated
	case isUnknown:
		return StateUnknown
	case isMissing:
		return StateMissing
	default:
		return StateCurrent
	}
}
