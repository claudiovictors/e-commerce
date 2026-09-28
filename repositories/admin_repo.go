package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/claudiovictors/api/models"
)

// AdminRepo handles persistence for administrator accounts.
type AdminRepo struct {
	pool *pgxpool.Pool
}

func NewAdminRepo(pool *pgxpool.Pool) *AdminRepo {
	return &AdminRepo{pool: pool}
}

func (r *AdminRepo) GetByEmail(ctx context.Context, email string) (models.Admin, error) {
	var a models.Admin
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, email, password_hash, created_at FROM admins WHERE email = $1`, email,
	).Scan(&a.ID, &a.Name, &a.Email, &a.PasswordHash, &a.CreatedAt)
	return a, err
}

func (r *AdminRepo) GetByID(ctx context.Context, id int64) (models.Admin, error) {
	var a models.Admin
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, email, password_hash, created_at FROM admins WHERE id = $1`, id,
	).Scan(&a.ID, &a.Name, &a.Email, &a.PasswordHash, &a.CreatedAt)
	return a, err
}

// NewsletterRepo handles persistence for newsletter subscriptions.
type NewsletterRepo struct {
	pool *pgxpool.Pool
}

func NewNewsletterRepo(pool *pgxpool.Pool) *NewsletterRepo {
	return &NewsletterRepo{pool: pool}
}

// Subscribe stores an email, ignoring duplicates.
func (r *NewsletterRepo) Subscribe(ctx context.Context, email string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO newsletters (email) VALUES ($1)
		ON CONFLICT (email) DO NOTHING`, email)
	return err
}

func (r *NewsletterRepo) Count(ctx context.Context) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM newsletters`).Scan(&n)
	return n, err
}
