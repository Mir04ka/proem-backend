package repository

import (
	"context"
	"errors"

	"proem-backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRepo struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) domain.UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(ctx context.Context, u *domain.User) error {
	query := `
		INSERT INTO users (id, username, email, password_hash, role, is_verified, verification_token, verification_expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.Exec(ctx, query,
		u.ID, u.Username, u.Email, u.PasswordHash, u.Role, u.IsVerified,
		u.VerificationToken, u.VerificationExpiresAt, u.CreatedAt, u.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "users_username_key" {
				return domain.ErrDuplicateUsername
			}
			return domain.ErrDuplicateEmail
		}
		return err
	}
	return nil
}

const userSelectCols = `
	id, username, email, password_hash, role, is_verified,
	verification_token, verification_expires_at,
	password_reset_token, password_reset_expires_at,
	created_at, updated_at
`

func (r *userRepo) getOne(ctx context.Context, query string, arg interface{}) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.QueryRow(ctx, query, arg).Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.IsVerified,
		&u.VerificationToken, &u.VerificationExpiresAt,
		&u.PasswordResetToken, &u.PasswordResetExpiresAt,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return u, nil
}

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return r.getOne(ctx, `SELECT `+userSelectCols+` FROM users WHERE id = $1`, id)
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return r.getOne(ctx, `SELECT `+userSelectCols+` FROM users WHERE LOWER(email) = LOWER($1)`, email)
}

func (r *userRepo) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	return r.getOne(ctx, `SELECT `+userSelectCols+` FROM users WHERE LOWER(username) = LOWER($1)`, username)
}

func (r *userRepo) GetByVerificationToken(ctx context.Context, token string) (*domain.User, error) {
	return r.getOne(ctx, `SELECT `+userSelectCols+` FROM users WHERE verification_token = $1`, token)
}

func (r *userRepo) GetByPasswordResetToken(ctx context.Context, token string) (*domain.User, error) {
	return r.getOne(ctx, `SELECT `+userSelectCols+` FROM users WHERE password_reset_token = $1`, token)
}

func (r *userRepo) List(ctx context.Context, limit, offset int) ([]*domain.UserProfile, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT u.id, u.username, u.created_at,
		       (
		           SELECT COUNT(*)
		           FROM articles a
		           WHERE a.author_id = u.id 
		             AND a.is_published = TRUE 
		             AND a.visibility = 'public' 
		             AND a.moderation_status = 'approved'
		       ) AS articles_count
		FROM users u
		ORDER BY articles_count DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := make([]*domain.UserProfile, 0)
	for rows.Next() {
		u := &domain.UserProfile{}
		if err := rows.Scan(&u.ID, &u.Username, &u.CreatedAt, &u.ArticlesCount); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, nil
}

func (r *userRepo) Update(ctx context.Context, u *domain.User) error {
	query := `
		UPDATE users
		SET username = $2, email = $3, password_hash = $4, role = $5, is_verified = $6,
		    verification_token = $7, verification_expires_at = $8,
		    password_reset_token = $9, password_reset_expires_at = $10,
		    updated_at = $11
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		u.ID, u.Username, u.Email, u.PasswordHash, u.Role, u.IsVerified,
		u.VerificationToken, u.VerificationExpiresAt,
		u.PasswordResetToken, u.PasswordResetExpiresAt,
		u.UpdatedAt,
	)
	return err
}
