package service

import (
	"context"
	"fmt"

	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/google/uuid"
)

// React records a like/dislike on a history entry. Voting the same way
// twice clears the vote; value 0 always clears it.
func (s *HistoryService) React(ctx context.Context, historyID, userID uuid.UUID, value int) (*domain.ReactionResult, error) {
	switch value {
	case domain.ReactionLike, domain.ReactionDislike, domain.ReactionNone:
	default:
		return nil, fmt.Errorf("%w: reaction must be -1, 0 or 1", ErrValidation)
	}
	current, err := s.repo.GetReaction(ctx, historyID, userID)
	if err != nil {
		return nil, err
	}
	if value == current {
		value = domain.ReactionNone
	}
	result, err := s.repo.SetReaction(ctx, historyID, userID, value)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
