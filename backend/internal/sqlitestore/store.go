package sqlitestore

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // mendaftarkan driver bernama "sqlite"
)

const viewsID = 1

type Store struct {
	db *sql.DB
}

func Open(ctx context.Context, path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS views (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	count INTEGER NOT NULL
	)`); err != nil {
		db.Close()
		return nil, fmt.Errorf("create table: %w", err)
	}

	if _, err := db.ExecContext(ctx, `INSERT OR IGNORE INTO views (id, count) VALUES (?, 0)`, viewsID); err != nil {
		db.Close()
		return nil, fmt.Errorf("seed views row: %w", err)
	}

	return &Store{db: db}, nil
}

// Get mengembalikan jumlah kunjungan saat ini.
func (s *Store) Get(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT count FROM views WHERE id = ?`, viewsID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("select views: %w", err)
	}
	return n, nil
}

// Increment menambah jumlah kunjungan sebanyak 1 dan mengembalikan nilai barunya.
func (s *Store) Increment(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `UPDATE views SET count = count + 1 WHERE id = ? RETURNING count`, viewsID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("increment views: %w", err)
	}
	return n, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}
