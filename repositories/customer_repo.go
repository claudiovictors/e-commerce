package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/claudiovictors/api/models"
)

// CustomerRepo handles persistence for storefront customers.
type CustomerRepo struct {
	pool *pgxpool.Pool
}

func NewCustomerRepo(pool *pgxpool.Pool) *CustomerRepo {
	return &CustomerRepo{pool: pool}
}

// Create inserts a customer and returns its new id.
func (r *CustomerRepo) Create(ctx context.Context, name, email, phone, passwordHash string) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO customers (name, email, phone, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		name, email, phone, passwordHash,
	).Scan(&id)
	return id, err
}

// GetByEmail returns a customer by email (case-insensitive).
func (r *CustomerRepo) GetByEmail(ctx context.Context, email string) (models.Customer, error) {
	var c models.Customer
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, email, phone, password_hash, created_at, updated_at
		FROM customers
		WHERE lower(email) = lower($1)`, email).
		Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Password, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return c, err
	}
	return c, nil
}

// GetByID returns a customer by id.
func (r *CustomerRepo) GetByID(ctx context.Context, id int64) (models.Customer, error) {
	var c models.Customer
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, email, phone, password_hash, created_at, updated_at
		FROM customers
		WHERE id = $1`, id).
		Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Password, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return c, err
	}
	return c, nil
}

// EmailExists reports whether any customer uses the given email.
func (r *CustomerRepo) EmailExists(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM customers WHERE lower(email) = lower($1))`, email).
		Scan(&exists)
	return exists, err
}
