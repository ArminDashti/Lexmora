package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/google/uuid"
)

type UserRepository struct {
	conn *sql.DB
}

func NewUserRepository(conn *sql.DB) *UserRepository {
	return &UserRepository{conn: conn}
}

const userColumns = `id, username, email, first_name, last_name, role, is_active, auth_provider, oauth_subject, email_verified, password_hash, created_at, updated_at, last_login_at, last_login_ip, last_login_user_agent, login_count`

func scanUser(scanner interface{ Scan(dest ...any) error }) (*domain.User, error) {
	var u domain.User
	var isActive, emailVerified int
	var lastLogin sql.NullTime
	if err := scanner.Scan(&u.ID, &u.Username, &u.Email, &u.FirstName, &u.LastName, &u.Role, &isActive, &u.AuthProvider, &u.OAuthSubject, &emailVerified, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt, &lastLogin, &u.LastLoginIP, &u.LastLoginUserAgent, &u.LoginCount); err != nil {
		return nil, err
	}
	u.IsActive = isActive != 0
	u.EmailVerified = emailVerified != 0
	if lastLogin.Valid {
		t := lastLogin.Time
		u.LastLoginAt = &t
	}
	return &u, nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	row := r.conn.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE username = ?`, username)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := r.conn.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE lower(email) = lower(?)`, email)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return u, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	row := r.conn.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE id = ?`, id.String())
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return u, nil
}

type UserListFilter struct {
	Search   string
	Role     string
	IsActive *bool
	Limit    int
	Offset   int
}

func (r *UserRepository) List(ctx context.Context, f UserListFilter) ([]domain.User, error) {
	query := `SELECT ` + userColumns + ` FROM users WHERE 1 = 1`
	args := []any{}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		query += ` AND (email LIKE ? OR username LIKE ? OR first_name LIKE ? OR last_name LIKE ?)`
		args = append(args, like, like, like, like)
	}
	if f.Role != "" {
		query += ` AND role = ?`
		args = append(args, f.Role)
	}
	if f.IsActive != nil {
		query += ` AND is_active = ?`
		active := 0
		if *f.IsActive {
			active = 1
		}
		args = append(args, active)
	}
	query += ` ORDER BY CASE role WHEN 'admin' THEN 0 ELSE 1 END, created_at ASC LIMIT ? OFFSET ?`
	args = append(args, f.Limit, f.Offset)

	rows, err := r.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := []domain.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("list users: %w", err)
		}
		users = append(users, *u)
	}
	return users, rows.Err()
}

type CreateUserInput struct {
	Username      string
	Email         string
	FirstName     string
	LastName      string
	Role          string
	IsActive      bool
	AuthProvider  string
	OAuthSubject  string
	EmailVerified bool
	PasswordHash  string
}

func (r *UserRepository) Create(ctx context.Context, in CreateUserInput) (*domain.User, error) {
	if in.AuthProvider == "" {
		in.AuthProvider = domain.AuthProviderPassword
	}
	row := r.conn.QueryRowContext(ctx, `
		INSERT INTO users (id, username, email, first_name, last_name, role, is_active, auth_provider, oauth_subject, email_verified, password_hash, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, strftime('%Y-%m-%d %H:%M:%f', 'now'), strftime('%Y-%m-%d %H:%M:%f', 'now'))
		RETURNING `+userColumns, uuid.New(), in.Username, strings.ToLower(in.Email), in.FirstName, in.LastName, in.Role, boolToInt(in.IsActive), in.AuthProvider, in.OAuthSubject, boolToInt(in.EmailVerified), in.PasswordHash)
	u, err := scanUser(row)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

type UpdateUserInput struct {
	Email     *string
	FirstName *string
	LastName  *string
	Role      *string
	IsActive  *bool
}

func (r *UserRepository) Update(ctx context.Context, id uuid.UUID, in UpdateUserInput) (*domain.User, error) {
	sets := []string{"updated_at = strftime('%Y-%m-%d %H:%M:%f', 'now')"}
	args := []any{}
	if in.Email != nil {
		sets = append(sets, "email = ?")
		args = append(args, strings.ToLower(*in.Email))
	}
	if in.FirstName != nil {
		sets = append(sets, "first_name = ?")
		args = append(args, *in.FirstName)
	}
	if in.LastName != nil {
		sets = append(sets, "last_name = ?")
		args = append(args, *in.LastName)
	}
	if in.Role != nil {
		sets = append(sets, "role = ?")
		args = append(args, *in.Role)
	}
	if in.IsActive != nil {
		sets = append(sets, "is_active = ?")
		args = append(args, boolToInt(*in.IsActive))
	}
	args = append(args, id.String())

	row := r.conn.QueryRowContext(ctx, `UPDATE users SET `+strings.Join(sets, ", ")+` WHERE id = ? RETURNING `+userColumns, args...)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}
	return u, nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	res, err := r.conn.ExecContext(ctx, `
		UPDATE users SET password_hash = ?, updated_at = strftime('%Y-%m-%d %H:%M:%f', 'now') WHERE id = ?
	`, passwordHash, id.String())
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) GetByOAuthSubject(ctx context.Context, provider, subject string) (*domain.User, error) {
	row := r.conn.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE auth_provider = ? AND oauth_subject = ?`, provider, subject)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by oauth subject: %w", err)
	}
	return u, nil
}

// LinkOAuthIdentity records the provider identity on an existing account
// (matched by verified email) without touching its password.
func (r *UserRepository) LinkOAuthIdentity(ctx context.Context, id uuid.UUID, provider, subject string, emailVerified bool) error {
	res, err := r.conn.ExecContext(ctx, `
		UPDATE users SET auth_provider = ?, oauth_subject = ?, email_verified = ?,
			updated_at = strftime('%Y-%m-%d %H:%M:%f', 'now')
		WHERE id = ?`, provider, subject, boolToInt(emailVerified), id.String())
	if err != nil {
		return fmt.Errorf("link oauth identity: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// LoginRecordInput is one sign-in attempt by a known account. Values are
// expected to be sanitized by the caller (see service.normalizeLoginInfo).
type LoginRecordInput struct {
	UserID       uuid.UUID
	IPAddress    string
	UserAgent    string
	AuthProvider string
	Successful   bool
}

// RecordLogin appends one row to the login audit trail. A successful
// attempt also refreshes the user's last-login snapshot and counter.
// Both writes share one transaction on the serialized SQLite connection.
func (r *UserRepository) RecordLogin(ctx context.Context, in LoginRecordInput) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if in.Successful {
		if _, err := tx.ExecContext(ctx, `
			UPDATE users SET
				last_login_at = strftime('%Y-%m-%d %H:%M:%f', 'now'),
				last_login_ip = ?,
				last_login_user_agent = ?,
				login_count = login_count + 1
			WHERE id = ?
		`, in.IPAddress, in.UserAgent, in.UserID.String()); err != nil {
			return fmt.Errorf("record login snapshot: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO user_login_history (id, user_id, ip_address, user_agent, auth_provider, successful)
		VALUES (?, ?, ?, ?, ?, ?)
	`, uuid.New().String(), in.UserID.String(), in.IPAddress, in.UserAgent, in.AuthProvider, boolToInt(in.Successful)); err != nil {
		return fmt.Errorf("record login history: %w", err)
	}
	return tx.Commit()
}

// ListLoginHistory returns the newest login attempts for one user.
func (r *UserRepository) ListLoginHistory(ctx context.Context, userID uuid.UUID, limit int) ([]domain.UserLoginRecord, error) {
	rows, err := r.conn.QueryContext(ctx, `
		SELECT id, user_id, ip_address, user_agent, auth_provider, successful, created_at
		FROM user_login_history
		WHERE user_id = ?
		ORDER BY created_at DESC, rowid DESC
		LIMIT ?
	`, userID.String(), limit)
	if err != nil {
		return nil, fmt.Errorf("list login history: %w", err)
	}
	defer rows.Close()

	records := []domain.UserLoginRecord{}
	for rows.Next() {
		var rec domain.UserLoginRecord
		var successful int
		var userID sql.NullString
		if err := rows.Scan(&rec.ID, &userID, &rec.IPAddress, &rec.UserAgent, &rec.AuthProvider, &successful, &rec.CreatedAt); err != nil {
			return nil, fmt.Errorf("list login history: %w", err)
		}
		if userID.Valid && userID.String != "" {
			if id, err := uuid.Parse(userID.String); err == nil {
				rec.UserID = &id
			}
		}
		rec.Successful = successful != 0
		records = append(records, rec)
	}
	return records, rows.Err()
}

func (r *UserRepository) CountActiveAdmins(ctx context.Context) (int, error) {
	var count int
	err := r.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin' AND is_active = 1`).Scan(&count)
	return count, err
}

func (r *UserRepository) Count(ctx context.Context) (int, error) {
	var count int
	err := r.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	return count, err
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
