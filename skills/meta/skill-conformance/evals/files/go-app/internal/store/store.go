package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("store: not found")

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) User(ctx context.Context, id int64) (string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, "SELECT name FROM users WHERE id = $1", id).Scan(&name)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("query user %d: %v", id, err)
	}
	return name, nil
}

func (s *Store) Rename(ctx context.Context, id int64, name string) error {
	res, err := s.db.ExecContext(ctx, "UPDATE users SET name = $1 WHERE id = $2", name, id)
	if err != nil {
		return fmt.Errorf("rename user %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		panic(err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
