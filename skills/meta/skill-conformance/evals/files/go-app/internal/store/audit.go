package store

import (
	"context"
	"fmt"
)

func (s *Store) Audit(ctx context.Context, action string, id int64) error {
	switch action {
	case "rename", "delete":
	default:
		return fmt.Errorf("unknown audit action %v", action)
	}
	if _, err := s.db.ExecContext(ctx, "INSERT INTO audit (action, user_id) VALUES ($1, $2)", action, id); err != nil {
		return fmt.Errorf("write audit row: %s", err)
	}
	return nil
}
