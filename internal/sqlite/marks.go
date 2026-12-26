package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/thirathawat/mr-monitor/internal/review"
)

// Marks keeps the marks on the merge requests of one GitLab.
type Marks struct {
	db        *sql.DB
	gitlabURL string
}

// Marks returns the marks on the merge requests of the GitLab at gitlabURL.
func (d *Database) Marks(gitlabURL string) *Marks {
	return &Marks{
		db:        d.db,
		gitlabURL: gitlabURL,
	}
}

// List returns every mark, sorted by merge request.
func (m *Marks) List(ctx context.Context) (marks []review.Mark, err error) {
	rows, err := m.db.QueryContext(ctx,
		`SELECT merge_request_id, kind, value FROM marks WHERE gitlab_url = ? ORDER BY merge_request_id, kind`,
		m.gitlabURL)
	if err != nil {
		return nil, fmt.Errorf("read the marks: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var mark review.Mark
		if err := rows.Scan(&mark.MergeRequestID, &mark.Kind, &mark.Value); err != nil {
			return nil, fmt.Errorf("read a mark: %w", err)
		}
		marks = append(marks, mark)
	}
	return marks, rows.Err()
}

// Save adds a mark, or replaces the one of the same kind.
func (m *Marks) Save(ctx context.Context, mark review.Mark) error {
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO marks (gitlab_url, merge_request_id, kind, value) VALUES (?, ?, ?, ?)
		ON CONFLICT DO UPDATE SET value = excluded.value`,
		m.gitlabURL, mark.MergeRequestID, mark.Kind, mark.Value)
	if err != nil {
		return fmt.Errorf("save a mark: %w", err)
	}
	return nil
}

// Delete removes a mark. It is no error when there is none.
func (m *Marks) Delete(ctx context.Context, mergeRequestID int64, kind review.MarkKind) error {
	_, err := m.db.ExecContext(ctx,
		`DELETE FROM marks WHERE gitlab_url = ? AND merge_request_id = ? AND kind = ?`,
		m.gitlabURL, mergeRequestID, kind)
	if err != nil {
		return fmt.Errorf("delete a mark: %w", err)
	}
	return nil
}

// DeleteExact removes a mark unless its value was replaced since.
func (m *Marks) DeleteExact(ctx context.Context, mark review.Mark) error {
	_, err := m.db.ExecContext(ctx,
		`DELETE FROM marks WHERE gitlab_url = ? AND merge_request_id = ? AND kind = ? AND value = ?`,
		m.gitlabURL, mark.MergeRequestID, mark.Kind, mark.Value)
	if err != nil {
		return fmt.Errorf("delete a mark: %w", err)
	}
	return nil
}

// ReplaceExact gives a mark another value unless it was replaced since.
func (m *Marks) ReplaceExact(ctx context.Context, mark review.Mark, value string) error {
	_, err := m.db.ExecContext(ctx,
		`UPDATE marks SET value = ? WHERE gitlab_url = ? AND merge_request_id = ? AND kind = ? AND value = ?`,
		value, m.gitlabURL, mark.MergeRequestID, mark.Kind, mark.Value)
	if err != nil {
		return fmt.Errorf("replace a mark: %w", err)
	}
	return nil
}
