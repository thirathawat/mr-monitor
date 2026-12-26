package sqlite

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/thirathawat/mr-monitor/internal/review"
)

func openDatabase(t *testing.T, path string) *Database {
	t.Helper()
	database, err := Open(t.Context(), path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})
	return database
}

func list(t *testing.T, marks *Marks) []review.Mark {
	t.Helper()
	list, err := marks.List(t.Context())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	return list
}

func save(t *testing.T, marks *Marks, saved ...review.Mark) {
	t.Helper()
	for _, mark := range saved {
		if err := marks.Save(t.Context(), mark); err != nil {
			t.Fatalf("Save(%+v) error = %v", mark, err)
		}
	}
}

func TestMarksAreKeptUntilTheyAreDeleted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new folder", "marks.db")
	marks := openDatabase(t, path).Marks("https://git.example.com")
	followed := review.Mark{
		MergeRequestID: 1,
		Kind:           review.MarkKindFollowed,
	}
	snoozed := review.Mark{
		MergeRequestID: 1,
		Kind:           review.MarkKindSnoozed,
		Value:          "first",
	}
	snoozedAgain := review.Mark{
		MergeRequestID: 1,
		Kind:           review.MarkKindSnoozed,
		Value:          "second",
	}
	other := review.Mark{
		MergeRequestID: 2,
		Kind:           review.MarkKindSnoozed,
		Value:          "other",
	}

	save(t, marks, followed, snoozed, other, snoozedAgain)

	// Another process, as after a restart, sees the same.
	reopened := openDatabase(t, path).Marks("https://git.example.com")
	if got, want := list(t, reopened), []review.Mark{followed, snoozedAgain, other}; !reflect.DeepEqual(got, want) {
		t.Errorf("List() = %v, want %v", got, want)
	}

	if err := marks.DeleteExact(t.Context(), snoozed); err != nil {
		t.Fatalf("DeleteExact() error = %v", err)
	}
	if got, want := list(t, marks), []review.Mark{followed, snoozedAgain, other}; !reflect.DeepEqual(got, want) {
		t.Errorf("List() after DeleteExact() of an older mark = %v, want %v", got, want)
	}
	if err := marks.DeleteExact(t.Context(), other); err != nil {
		t.Fatalf("DeleteExact() error = %v", err)
	}
	if got, want := list(t, marks), []review.Mark{followed, snoozedAgain}; !reflect.DeepEqual(got, want) {
		t.Errorf("List() after DeleteExact() = %v, want %v", got, want)
	}

	for range 2 {
		if err := marks.Delete(t.Context(), 1, review.MarkKindSnoozed); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
	}
	if got, want := list(t, marks), []review.Mark{followed}; !reflect.DeepEqual(got, want) {
		t.Errorf("List() after Delete() = %v, want %v", got, want)
	}
}

// Two GitLabs use the same IDs for different merge requests.
func TestMarksOfAnotherGitLabStayApart(t *testing.T) {
	database := openDatabase(t, filepath.Join(t.TempDir(), "marks.db"))
	save(t, database.Marks("https://one.example.com"), review.Mark{
		MergeRequestID: 1,
		Kind:           review.MarkKindFollowed,
	})

	if got := list(t, database.Marks("https://two.example.com")); len(got) != 0 {
		t.Errorf("List() of another GitLab = %v, want none", got)
	}
}

func TestOpenRefusesAPathThatIsNotADatabase(t *testing.T) {
	if _, err := Open(t.Context(), t.TempDir()); err == nil {
		t.Error("Open() of a folder error = nil, want an error")
	}
}

func TestReplaceExactChangesOnlyTheMarkAsItWas(t *testing.T) {
	marks := openDatabase(t, filepath.Join(t.TempDir(), "marks.db")).Marks("https://git.example.com")
	snoozed := review.Mark{
		MergeRequestID: 1,
		Kind:           review.MarkKindSnoozed,
		Value:          "first",
	}
	replaced := review.Mark{
		MergeRequestID: 1,
		Kind:           review.MarkKindSnoozed,
		Value:          "second",
	}
	other := review.Mark{
		MergeRequestID: 2,
		Kind:           review.MarkKindSnoozed,
		Value:          "first",
	}
	save(t, marks, snoozed, other)

	// The second time, the mark is no longer as it was.
	for _, value := range []string{"second", "third"} {
		if err := marks.ReplaceExact(t.Context(), snoozed, value); err != nil {
			t.Fatalf("ReplaceExact() error = %v", err)
		}
	}

	if got, want := list(t, marks), []review.Mark{replaced, other}; !reflect.DeepEqual(got, want) {
		t.Errorf("List() after ReplaceExact() = %v, want %v", got, want)
	}
}
