package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/google/uuid"
)

func (r *HistoryRepository) historyExists(ctx context.Context, historyID uuid.UUID) error {
	var one int
	err := r.conn.QueryRowContext(ctx, `SELECT 1 FROM history WHERE id = ?`, historyID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check history: %w", err)
	}
	return nil
}

// GetReaction returns the user's current vote on a history entry (0 when none).
func (r *HistoryRepository) GetReaction(ctx context.Context, historyID, userID uuid.UUID) (int, error) {
	var value int
	err := r.conn.QueryRowContext(ctx,
		`SELECT COALESCE((SELECT value FROM history_reactions WHERE history_id = ? AND user_id = ?), 0)`,
		historyID, userID).Scan(&value)
	if err != nil {
		return 0, fmt.Errorf("get reaction: %w", err)
	}
	return value, nil
}

func (r *HistoryRepository) ReactionCounts(ctx context.Context, historyID, userID uuid.UUID) (domain.ReactionResult, error) {
	var result domain.ReactionResult
	err := r.conn.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM history_reactions WHERE history_id = ? AND value = 1),
			(SELECT COUNT(*) FROM history_reactions WHERE history_id = ? AND value = -1),
			(SELECT COALESCE((SELECT value FROM history_reactions WHERE history_id = ? AND user_id = ?), 0))
	`, historyID, historyID, historyID, userID).Scan(&result.Likes, &result.Dislikes, &result.MyReaction)
	if err != nil {
		return result, fmt.Errorf("reaction counts: %w", err)
	}
	return result, nil
}

// SetReaction sets the user's vote (value 0 clears it) and returns fresh counts.
func (r *HistoryRepository) SetReaction(ctx context.Context, historyID, userID uuid.UUID, value int) (domain.ReactionResult, error) {
	if err := r.historyExists(ctx, historyID); err != nil {
		return domain.ReactionResult{}, err
	}
	if value == domain.ReactionNone {
		if _, err := r.conn.ExecContext(ctx, `DELETE FROM history_reactions WHERE history_id = ? AND user_id = ?`, historyID, userID); err != nil {
			return domain.ReactionResult{}, fmt.Errorf("clear reaction: %w", err)
		}
	} else {
		_, err := r.conn.ExecContext(ctx, `
			INSERT INTO history_reactions (history_id, user_id, value)
			VALUES (?, ?, ?)
			ON CONFLICT(history_id, user_id)
			DO UPDATE SET value = excluded.value,
			              updated_at = strftime('%Y-%m-%d %H:%M:%f', 'now')
		`, historyID, userID, value)
		if err != nil {
			return domain.ReactionResult{}, fmt.Errorf("set reaction: %w", err)
		}
	}
	return r.ReactionCounts(ctx, historyID, userID)
}
