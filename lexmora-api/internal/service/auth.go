package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/ArminDashti/lexmora-api/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountDisabled    = errors.New("account is disabled")
)

type AuthService struct {
	userRepo  *repository.UserRepository
	jwtSecret []byte
}

func NewAuthService(userRepo *repository.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{userRepo: userRepo, jwtSecret: []byte(jwtSecret)}
}

type jwtClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

type AdminSeed struct {
	Email     string
	FirstName string
	LastName  string
	Password  string
}

// EnsureAdminUser creates the bootstrap admin (by email) when missing.
// Existing accounts are never overwritten, so changing ADMIN_PASSWORD
// later does not reset a password an admin already changed.
func (s *AuthService) EnsureAdminUser(ctx context.Context, seed AdminSeed) error {
	email := strings.ToLower(strings.TrimSpace(seed.Email))
	if email == "" {
		return nil
	}
	if _, err := s.userRepo.GetByEmail(ctx, email); err == nil {
		return nil
	} else if !errors.Is(err, repository.ErrNotFound) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(seed.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	_, err = s.userRepo.Create(ctx, repository.CreateUserInput{
		Username:     email,
		Email:        email,
		FirstName:    seed.FirstName,
		LastName:     seed.LastName,
		Role:         domain.RoleAdmin,
		IsActive:     true,
		PasswordHash: string(hash),
	})
	return err
}

// Login accepts an email address or a legacy username as the identifier.
func (s *AuthService) Login(ctx context.Context, identifier, password string) (*domain.LoginResponse, error) {
	identifier = strings.TrimSpace(identifier)
	user, err := s.userRepo.GetByEmail(ctx, identifier)
	if errors.Is(err, repository.ErrNotFound) {
		user, err = s.userRepo.GetByUsername(ctx, identifier)
	}
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if user.PasswordHash == "" {
		// OAuth-only account: no password to compare against.
		return nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, ErrAccountDisabled
	}

	return s.loginResponse(ctx, user)
}

type RegisterParams struct {
	Email     string
	FirstName string
	LastName  string
	Password  string
}

// Register creates a self-service email/password account and signs it in.
func (s *AuthService) Register(ctx context.Context, p RegisterParams) (*domain.LoginResponse, error) {
	email, err := normalizeEmail(p.Email)
	if err != nil {
		return nil, err
	}
	firstName := strings.TrimSpace(p.FirstName)
	lastName := strings.TrimSpace(p.LastName)
	if firstName == "" {
		return nil, fmt.Errorf("%w: first_name is required", ErrValidation)
	}
	if lastName == "" {
		return nil, fmt.Errorf("%w: last_name is required", ErrValidation)
	}
	if err := validatePassword(p.Password); err != nil {
		return nil, err
	}
	if _, err := s.userRepo.GetByEmail(ctx, email); err == nil {
		return nil, ErrEmailTaken
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user, err := s.userRepo.Create(ctx, repository.CreateUserInput{
		Username:     email,
		Email:        email,
		FirstName:    firstName,
		LastName:     lastName,
		Role:         domain.RoleUser,
		IsActive:     true,
		AuthProvider: domain.AuthProviderPassword,
		PasswordHash: string(hash),
	})
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, ErrEmailTaken
		}
		return nil, err
	}
	return s.loginResponse(ctx, user)
}

// LoginWithOAuth signs in an existing account matched by verified email (or
// provider subject) or creates a new OAuth-only account on first sign-in.
// ponytail: one auth_provider/subject per user, so a second OAuth provider
// signing in with the same verified email reuses the account; upgrade to an
// identities table if per-provider linking is ever needed.
func (s *AuthService) LoginWithOAuth(ctx context.Context, info *OAuthUserInfo) (*domain.LoginResponse, error) {
	email, err := normalizeEmail(info.Email)
	if err != nil {
		return nil, err
	}
	user, err := s.userRepo.GetByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) && info.Subject != "" {
		user, err = s.userRepo.GetByOAuthSubject(ctx, info.Provider, info.Subject)
	}
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	if err == nil {
		if !user.IsActive {
			return nil, ErrAccountDisabled
		}
		if user.OAuthSubject == "" {
			if linkErr := s.userRepo.LinkOAuthIdentity(ctx, user.ID, info.Provider, info.Subject, info.EmailVerified); linkErr != nil {
				return nil, linkErr
			}
		} else if user.AuthProvider == domain.AuthProviderPassword && info.EmailVerified {
			_ = s.userRepo.LinkOAuthIdentity(ctx, user.ID, info.Provider, info.Subject, true)
		}
		return s.loginResponse(ctx, user)
	}

	firstName, lastName := info.FirstName, info.LastName
	if firstName == "" {
		firstName = strings.Split(email, "@")[0]
	}
	user, err = s.userRepo.Create(ctx, repository.CreateUserInput{
		Username:      email,
		Email:         email,
		FirstName:     firstName,
		LastName:      lastName,
		Role:          domain.RoleUser,
		IsActive:      true,
		AuthProvider:  info.Provider,
		OAuthSubject:  info.Subject,
		EmailVerified: info.EmailVerified,
		PasswordHash:  "",
	})
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, ErrEmailTaken
		}
		return nil, err
	}
	return s.loginResponse(ctx, user)
}

func (s *AuthService) loginResponse(ctx context.Context, user *domain.User) (*domain.LoginResponse, error) {
	// Best effort: a failed touch must not block sign-in.
	_ = s.userRepo.TouchLastLogin(ctx, user.ID)

	token, err := s.createToken(user)
	if err != nil {
		return nil, err
	}

	return &domain.LoginResponse{
		Token:     token,
		UserID:    user.ID.String(),
		Username:  user.Username,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Role:      user.Role,
		IsActive:  user.IsActive,
	}, nil
}

func (s *AuthService) CurrentUser(ctx context.Context, userID string) (*domain.User, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}
	return s.userRepo.GetByID(ctx, id)
}

func (s *AuthService) createToken(user *domain.User) (string, error) {
	claims := jwtClaims{
		UserID:   user.ID.String(),
		Username: user.Username,
		Email:    user.Email,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *AuthService) ValidateToken(tokenStr string) (*jwtClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &jwtClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*jwtClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func (s *AuthService) ParseUserID(claims *jwtClaims) (uuid.UUID, error) {
	return uuid.Parse(claims.UserID)
}
