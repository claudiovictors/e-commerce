package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/claudiovictors/api/models"
)

// CategoryRepo handles persistence for categories.
type CategoryRepo struct {
	pool *pgxpool.Pool
}

func NewCategoryRepo(pool *pgxpool.Pool) *CategoryRepo {
	return &CategoryRepo{pool: pool}
}

const categoryColumns = `id, name, slug, description, image, status, created_at, updated_at`

func scanCategory(row pgxRow) (models.Category, error) {
	var c models.Category
	err := row.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.Image, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func (r *CategoryRepo) All(ctx context.Context) ([]models.Category, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+categoryColumns+` FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Category
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Active returns only enabled categories, with product counts.
func (r *CategoryRepo) Active(ctx context.Context) ([]models.Category, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+categoryColumns+` FROM categories
		WHERE status = true
		ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Category
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// WithCounts returns categories joined with the number of active products.
type CategoryCount struct {
	models.Category
	ProductCount int
}

func (r *CategoryRepo) ActiveWithCounts(ctx context.Context) ([]CategoryCount, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id, c.name, c.slug, c.description, c.image, c.status, c.created_at, c.updated_at,
		       COUNT(p.id) FILTER (WHERE p.status = true) AS product_count
		FROM categories c
		LEFT JOIN products p ON p.category_id = c.id
		WHERE c.status = true
		GROUP BY c.id
		ORDER BY c.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CategoryCount
	for rows.Next() {
		var cc CategoryCount
		err := rows.Scan(&cc.ID, &cc.Name, &cc.Slug, &cc.Description, &cc.Image, &cc.Status, &cc.CreatedAt, &cc.UpdatedAt, &cc.ProductCount)
		if err != nil {
			return nil, err
		}
		out = append(out, cc)
	}
	return out, rows.Err()
}

func (r *CategoryRepo) GetBySlug(ctx context.Context, slug string) (models.Category, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+categoryColumns+` FROM categories WHERE slug = $1`, slug)
	return scanCategory(row)
}

func (r *CategoryRepo) GetByID(ctx context.Context, id int64) (models.Category, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+categoryColumns+` FROM categories WHERE id = $1`, id)
	return scanCategory(row)
}

func (r *CategoryRepo) Create(ctx context.Context, c models.Category) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO categories (name, slug, description, image, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		c.Name, c.Slug, c.Description, c.Image, c.Status,
	).Scan(&id)
	return id, err
}

func (r *CategoryRepo) Update(ctx context.Context, c models.Category) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE categories SET
			name = $2, slug = $3, description = $4, image = $5, status = $6, updated_at = now()
		WHERE id = $1`,
		c.ID, c.Name, c.Slug, c.Description, c.Image, c.Status,
	)
	return err
}

func (r *CategoryRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM categories WHERE id = $1`, id)
	return err
}

// SlugExists reports whether another category (with a different id) uses slug.
func (r *CategoryRepo) SlugExists(ctx context.Context, slug string, exceptID int64) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM categories WHERE slug = $1 AND id <> $2)`,
		slug, exceptID,
	).Scan(&exists)
	return exists, err
}

// helper used to keep scanning logic unified
