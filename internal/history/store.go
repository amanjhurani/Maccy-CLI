package history

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"github.com/you/clipd/internal/types"
)

type Store struct {
	db *sql.DB
}

func dbPath() string {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".config", "clipd")
	_ = os.MkdirAll(dir, 0755)
	return filepath.Join(dir, "history.db")
}

func New() (*Store, error) {
	db, err := sql.Open("sqlite3", dbPath())
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS entries (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			text       TEXT NOT NULL UNIQUE,
			type       TEXT NOT NULL DEFAULT 'text',
			pinned     INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_created ON entries(created_at DESC);
	`)
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Add(text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	t := types.DetectType(text)
	// If already exists, update timestamp and move to top
	_, err := s.db.Exec(`
		INSERT INTO entries (text, type, created_at)
		VALUES (?, ?, ?)
		ON CONFLICT(text) DO UPDATE SET created_at = excluded.created_at
	`, text, string(t), time.Now())
	return err
}

func (s *Store) All() ([]types.Entry, error) {
	return s.query(`SELECT id, text, type, pinned, created_at FROM entries ORDER BY pinned DESC, created_at DESC LIMIT 500`)
}

func (s *Store) Search(q string) ([]types.Entry, error) {
	like := "%" + q + "%"
	return s.query(`SELECT id, text, type, pinned, created_at FROM entries WHERE text LIKE ? ORDER BY pinned DESC, created_at DESC LIMIT 200`, like)
}

func (s *Store) FilterByType(t types.EntryType) ([]types.Entry, error) {
	return s.query(`SELECT id, text, type, pinned, created_at FROM entries WHERE type = ? ORDER BY pinned DESC, created_at DESC LIMIT 200`, string(t))
}

func (s *Store) Pinned() ([]types.Entry, error) {
	return s.query(`SELECT id, text, type, pinned, created_at FROM entries WHERE pinned = 1 ORDER BY created_at DESC`)
}

func (s *Store) TogglePin(id int64) error {
	_, err := s.db.Exec(`UPDATE entries SET pinned = NOT pinned WHERE id = ?`, id)
	return err
}

func (s *Store) Delete(id int64) error {
	_, err := s.db.Exec(`DELETE FROM entries WHERE id = ?`, id)
	return err
}

func (s *Store) Clear() error {
	_, err := s.db.Exec(`DELETE FROM entries WHERE pinned = 0`)
	return err
}

func (s *Store) ClearAll() error {
	_, err := s.db.Exec(`DELETE FROM entries`)
	return err
}

func (s *Store) query(q string, args ...interface{}) ([]types.Entry, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Entry
	for rows.Next() {
		var e types.Entry
		var pinned int
		var t string
		if err := rows.Scan(&e.ID, &e.Text, &t, &pinned, &e.CreatedAt); err != nil {
			continue
		}
		e.Type = types.EntryType(t)
		e.Pinned = pinned == 1
		out = append(out, e)
	}
	return out, nil
}

func (s *Store) Close() {
	s.db.Close()
}
