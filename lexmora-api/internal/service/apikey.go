package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/ArminDashti/lexmora-api/internal/repository"
	"github.com/google/uuid"
)

var ErrInvalidApiKey = errors.New("invalid api key")

const (
	apiKeyTokenBytes   = 32 // 256 bits of entropy, hex-encoded
	apiKeyPrefixLength = 11 // "lx_" + 8 hex chars, enough to recognize a key in a list
	maxApiKeyNameLen   = 100
)

// IsApiKeyToken reports whether a presented credential is an API key
// rather than a JWT session token.
func IsApiKeyToken(token string) bool {
	return strings.HasPrefix(token, domain.ApiKeyTokenPrefix)
}

func hashApiKeyToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

type ApiKeyService struct {
	userRepo   *repository.UserRepository
	apiKeyRepo *repository.ApiKeyRepository
}

func NewApiKeyService(userRepo *repository.UserRepository, apiKeyRepo *repository.ApiKeyRepository) *ApiKeyService {
	return &ApiKeyService{userRepo: userRepo, apiKeyRepo: apiKeyRepo}
}

// Create issues a new API key for the user. The plaintext token is
// returned exactly once; only its SHA-256 hash is persisted. Tokens are
// high-entropy random values, so a fast hash (unlike passwords) is safe.
func (s *ApiKeyService) Create(ctx context.Context, userID uuid.UUID, name string) (*domain.CreatedApiKey, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrAccountDisabled
	}

	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(name))
	if len([]rune(name)) > maxApiKeyNameLen {
		return nil, fmt.Errorf("%w: name must be at most %d characters", ErrValidation, maxApiKeyNameLen)
	}

	raw := make([]byte, apiKeyTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("generate api key: %w", err)
	}
	token := domain.ApiKeyTokenPrefix + hex.EncodeToString(raw)

	key, err := s.apiKeyRepo.Create(ctx, userID, name, hashApiKeyToken(token), token[:apiKeyPrefixLength])
	if err != nil {
		return nil, err
	}
	return &domain.CreatedApiKey{ApiKey: *key, Key: token}, nil
}

// List returns the user's keys, newest first, without secret material.
func (s *ApiKeyService) List(ctx context.Context, userID uuid.UUID) ([]domain.ApiKey, error) {
	return s.apiKeyRepo.ListByUser(ctx, userID)
}

// Revoke deletes one of the user's own keys.
func (s *ApiKeyService) Revoke(ctx context.Context, userID, keyID uuid.UUID) error {
	return s.apiKeyRepo.Delete(ctx, userID, keyID)
}

// Authenticate resolves a presented API-key token to its active owner and
// stamps last-used (best effort: usage tracking never blocks the request).
func (s *ApiKeyService) Authenticate(ctx context.Context, token string) (*domain.User, *domain.ApiKey, error) {
	key, err := s.apiKeyRepo.GetByHash(ctx, hashApiKeyToken(token))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, ErrInvalidApiKey
		}
		return nil, nil, err
	}
	user, err := s.userRepo.GetByID(ctx, key.UserID)
	if err != nil || !user.IsActive {
		return nil, nil, ErrInvalidApiKey
	}
	_ = s.apiKeyRepo.TouchLastUsed(ctx, key.ID)
	return user, key, nil
}
