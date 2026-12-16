// Package history persists opaque posts with an atomic read marker and outbox.
package history

import (
	"database/sql"
	"errors"
	_ "modernc.org/sqlite"
	"net/url"
	"path/filepath"
	"runtime"
)

type Store struct{ db *sql.DB }
type Entry struct {
	ID   string
	Body []byte
}

func Open(path string) (*Store, error) {
	p, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	p = filepath.ToSlash(p)
	if runtime.GOOS == "windows" {
		p = "/" + p
	}
	u := url.URL{Scheme: "file", Path: p}
	db, err := sql.Open("sqlite", u.String()+"?_pragma=busy_timeout(2000)&_pragma=synchronous(FULL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("CREATE TABLE IF NOT EXISTS posts(id TEXT PRIMARY KEY,body BLOB NOT NULL); CREATE TABLE IF NOT EXISTS local_clock(k INTEGER PRIMARY KEY, ticks INTEGER NOT NULL)"); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Read(visit func(Entry) error) (uint64, error) {
	var clock uint64
	if err := s.db.QueryRow("SELECT ticks FROM local_clock WHERE k=1").Scan(&clock); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	rows, err := s.db.Query("SELECT id,body FROM posts ORDER BY rowid")
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var v Entry
		if err = rows.Scan(&v.ID, &v.Body); err != nil {
			return 0, err
		}
		if err = visit(v); err != nil {
			return 0, err
		}
	}
	return clock, rows.Err()
}
func (s *Store) Commit(clock uint64, entries []Entry) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, v := range entries {
		if _, err = tx.Exec("INSERT INTO posts(id,body) VALUES(?,?) ON CONFLICT(id) DO UPDATE SET body=excluded.body", v.ID, v.Body); err != nil {
			return err
		}
	}
	if _, err = tx.Exec("INSERT OR REPLACE INTO local_clock VALUES(1,?)", clock); err != nil {
		return err
	}
	return tx.Commit()
}
