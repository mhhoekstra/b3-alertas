package store

import (
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS sent_news (
	id	INTEGER PRIMARY KEY,
	code	TEXT NOT NULL,
	headline TEXT NOT NULL,
	published_at TEXT NOT NULL,
	sent_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);`

type Store struct {
	db *sql.DB
}

func New(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("abrindo banco: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping no banco: %w", err)
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("exec schema: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Exists(id int64) (bool, error) {
	var dummy int
	err := s.db.QueryRow("SELECT 1 FROM sent_news WHERE id = ? LIMIT 1", id).Scan(&dummy)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("consultando notícia: %w", err)
	}

	return true, nil
}

func (s *Store) MarkSent(id int64, code, headline, publishedAt string) error {

	_, err := s.db.Exec("INSERT OR IGNORE INTO sent_news (id, code, headline, published_at) VALUES (?, ?, ?, ?)", id, code, headline, publishedAt)

	if err != nil {
		return fmt.Errorf("salvando notícia: %w", err)
	}

	return nil
}
