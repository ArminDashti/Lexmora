package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/ArminDashti/lexmora-api/internal/repository"
)

var (
	ErrEmailTaken    = errors.New("email already exists")
	ErrUsernameTaken = errors.New("username already exists")
	ErrLastAdmin     = errors.New("cannot demote or deactivate the last active admin")
	ErrSelfDemote    = errors.New("you cannot demote or deactivate your own account")
	ErrValidation    = errors.New("validation failed")
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

type CreateUserParams struct {
	Email     string
	FirstName string
	LastName  string
	Username  string // optional; defaults to the email address
	Password  string
	Role      string
	IsActive  *bool
}

func (s *UserService) List(ctx context.Context, f repository.UserListFilter) ([]domain.User, error) {
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 100
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	f.Role = strings.ToLower(strings.TrimSpace(f.Role))
	if f.Role != "" && f.Role != domain.RoleAdmin && f.Role != domain.RoleUser {
		return nil, fmt.Errorf("%w: role must be admin or user", ErrValidation)
	}
	f.Search = strings.TrimSpace(f.Search)
	return s.userRepo.List(ctx, f)
}

func (s *UserService) Create(ctx context.Context, p CreateUserParams) (*domain.User, error) {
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
	role, err := normalizeRole(p.Role)
	if err != nil {
		return nil, err
	}
	username := strings.TrimSpace(p.Username)
	if username == "" {
		username = email
	}

	if _, err := s.userRepo.GetByEmail(ctx, email); err == nil {
		return nil, ErrEmailTaken
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	if _, err := s.userRepo.GetByUsername(ctx, username); err == nil {
		return nil, ErrUsernameTaken
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	isActive := true
	if p.IsActive != nil {
		isActive = *p.IsActive
	}
	user, err := s.userRepo.Create(ctx, repository.CreateUserInput{
		Username:     username,
		Email:        email,
		FirstName:    firstName,
		LastName:     lastName,
		Role:         role,
		IsActive:     isActive,
		PasswordHash: string(hash),
	})
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, ErrEmailTaken
		}
		return nil, err
	}
	return user, nil
}

func (s *UserService) Update(ctx context.Context, actorID, targetID uuid.UUID, in repository.UpdateUserInput) (*domain.User, error) {
	target, err := s.userRepo.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}

	if in.Email != nil {
		email, err := normalizeEmail(*in.Email)
		if err != nil {
			return nil, err
		}
		*in.Email = email
		if !strings.EqualFold(email, target.Email) {
			if other, err := s.userRepo.GetByEmail(ctx, email); err == nil && other.ID != target.ID {
				return nil, ErrEmailTaken
			} else if err != nil && !errors.Is(err, repository.ErrNotFound) {
				return nil, err
			}
		}
	}
	if in.FirstName != nil {
		in.FirstName = ptr(strings.TrimSpace(*in.FirstName))
		if *in.FirstName == "" {
			return nil, fmt.Errorf("%w: first_name is required", ErrValidation)
		}
	}
	if in.LastName != nil {
		in.LastName = ptr(strings.TrimSpace(*in.LastName))
		if *in.LastName == "" {
			return nil, fmt.Errorf("%w: last_name is required", ErrValidation)
		}
	}
	if in.Role != nil {
		role, err := normalizeRole(*in.Role)
		if err != nil {
			return nil, err
		}
		in.Role = &role
	}

	losesAdmin := target.Role == domain.RoleAdmin && target.IsActive &&
		((in.Role != nil && *in.Role != domain.RoleAdmin) || (in.IsActive != nil && !*in.IsActive))
	if losesAdmin && actorID == targetID {
		return nil, ErrSelfDemote
	}
	if losesAdmin {
		count, err := s.userRepo.CountActiveAdmins(ctx)
		if err != nil {
			return nil, err
		}
		if count <= 1 {
			return nil, ErrLastAdmin
		}
	}

	updated, err := s.userRepo.Update(ctx, targetID, in)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, ErrEmailTaken
		}
		return nil, err
	}
	return updated, nil
}

func (s *UserService) ResetPassword(ctx context.Context, targetID uuid.UUID, password string) error {
	if _, err := s.userRepo.GetByID(ctx, targetID); err != nil {
		return err
	}
	if err := validatePassword(password); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	return s.userRepo.UpdatePassword(ctx, targetID, string(hash))
}

// LoginHistory returns the newest login attempts for one user (admin-only
// route). The limit is clamped so a stray query cannot dump the whole table.
func (s *UserService) LoginHistory(ctx context.Context, userID uuid.UUID, limit int) ([]domain.UserLoginRecord, error) {
	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	return s.userRepo.ListLoginHistory(ctx, userID, limit)
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email, "@") {
		return "", fmt.Errorf("%w: email is invalid", ErrValidation)
	}
	return email, nil
}

func normalizeRole(role string) (string, error) {
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "" {
		return domain.RoleUser, nil
	}
	if role != domain.RoleAdmin && role != domain.RoleUser {
		return "", fmt.Errorf("%w: role must be admin or user", ErrValidation)
	}
	return role, nil
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", ErrValidation)
	}
	return nil
}

func ptr(s string) *string { return &s }
