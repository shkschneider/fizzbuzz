package stats

import (
	"database/sql"

	_ "modernc.org/sqlite"

	"fizzbuzz/core"
)

type Sqlite struct {
	db *sql.DB
}

func NewSqlite(path string) (*Sqlite, error) {
	if path == "" {
		path = "stats.db"
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS stats (
			uri TEXT PRIMARY KEY,
			count INTEGER NOT NULL DEFAULT 0
		)
	`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Sqlite{db: db}, nil
}

func (s *Sqlite) Close() error {
	return s.db.Close()
}

func (s *Sqlite) Put(uri string) {
	// non-blocking fire-and-forget
	go func() {
		if _, err := s.db.Exec(`
			INSERT INTO stats (uri, count) VALUES (?, 1)
			ON CONFLICT(uri) DO UPDATE SET count = count + 1
		`, uri) ; err != nil {
			// report but keep going
			core.Logger.Error(err.Error())
		}
	}()
}

func (s *Sqlite) Get() (uint, string) {
	var uri string
	var count int
	if err := s.db.QueryRow(`
		SELECT uri, count FROM stats ORDER BY count DESC LIMIT 1
	`).Scan(&uri, &count) ; err != nil {
		// report but keep going
		core.Logger.Error(err.Error())
		return 0, ""
	}
	return uint(count), uri
}
