// Package sqlite keeps the marks of the viewer in one file on this machine.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // Registers the driver.
)

// A mark belongs to one GitLab, because two of them use the same IDs.
const schema = `
CREATE TABLE IF NOT EXISTS marks (
	gitlab_url       TEXT    NOT NULL,
	merge_request_id INTEGER NOT NULL,
	kind             TEXT    NOT NULL,
	value            TEXT    NOT NULL,
	PRIMARY KEY (gitlab_url, merge_request_id, kind)
) STRICT, WITHOUT ROWID`

// Database is an open file. It is safe for concurrent use.
type Database struct {
	db *sql.DB
}

// Open opens the file at path, and creates it with its folder when it is missing.
func Open(ctx context.Context, path string) (*Database, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create the folder of the database: %w", err)
	}
	// A second app on the same file waits for its turn instead of failing.
	source := url.URL{
		Scheme:   "file",
		OmitHost: true,
		Path:     filepath.ToSlash(path),
		RawQuery: "_pragma=busy_timeout(5000)",
	}
	db, err := sql.Open("sqlite", source.String())
	if err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return nil, errors.Join(fmt.Errorf("prepare the database %s: %w", path, err), db.Close())
	}
	return &Database{db: db}, nil
}

// Close closes the file.
func (d *Database) Close() error { return d.db.Close() }
