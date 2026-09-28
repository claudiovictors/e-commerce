package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/claudiovictors/api/models"
)

// ProductRepo handles persistence for products.
type ProductRepo struct {
	pool *pgxpool.Pool
}

func NewProductRepo(pool *pgxpool.Pool) *ProductRepo {
	return &ProductRepo{pool: pool}
}

const productColumns = `p.id, p.name, p.slug, p.description, p.price, p.compare_price,
	p.category_id, p.stock, p.sold, p.status, p.featured, p.created_at, p.updated_at`

const productCardSelect = `
	SELECT ` + productColumns + `,
	       COALESCE(c.name, '') AS category_name,
	       COALESCE(c.slug, '') AS category_slug,
	       COALESCE(pi.image, '') AS main_image
	FROM products p
	LEFT JOIN categories c ON c.id = p.category_id
	LEFT JOIN LATERAL (
		SELECT image FROM product_images
		WHERE product_id = p.id
		ORDER BY position ASC, id ASC
		LIMIT 1
	) pi ON true`

func scanProductCard(row pgxRow) (models.Product, error) {
	var p models.Product
	err := row.Scan(
		&p.ID, &p.Name, &p.Slug, &p.Description, &p.Price, &p.ComparePrice,
		&p.CategoryID, &p.Stock, &p.Sold, &p.Status, &p.Featured, &p.CreatedAt, &p.UpdatedAt,
		&p.CategoryName, &p.CategorySlug, &p.MainImage,
	)
	return p, err
}

func scanProduct(row pgxRow) (models.Product, error) {
	var p models.Product
	err := row.Scan(
		&p.ID, &p.Name, &p.Slug, &p.Description, &p.Price, &p.ComparePrice,
		&p.CategoryID, &p.Stock, &p.Sold, &p.Status, &p.Featured, &p.CreatedAt, &p.UpdatedAt,
		&p.CategoryName, &p.CategorySlug,
	)
	return p, err
}

// ProductFilter narrows the product listing. Empty/zero values are ignored.
type ProductFilter struct {
	CategorySlug string
	Query        string
	Sort         string // newest | price_asc | price_desc | bestsellers
	MinPrice     *float64
	MaxPrice     *float64
	Size         string
	InStock      bool
	FeaturedOnly bool
	IncludeAll   bool // if true, ignores status (admin)
	Limit        int
	Offset       int
}

// List returns products for the storefront (active only) or admin (all).
func (r *ProductRepo) List(ctx context.Context, f ProductFilter) ([]models.Product, error) {
	where, args := buildWhere(f)
	whereClause := ""
	if where != "" {
		whereClause = " WHERE " + where
	}

	order := "p.created_at DESC, p.id DESC"
	switch f.Sort {
	case "price_asc":
		order = "p.price ASC, p.id ASC"
	case "price_desc":
		order = "p.price DESC, p.id DESC"
	case "bestsellers":
		order = "p.sold DESC, p.id ASC"
	}

	sql := productCardSelect + whereClause + " ORDER BY " + order

	if f.Limit > 0 {
		sql += fmt.Sprintf(" LIMIT $%d", len(args)+1)
		args = append(args, f.Limit)
	}
	if f.Offset > 0 {
		sql += fmt.Sprintf(" OFFSET $%d", len(args)+1)
		args = append(args, f.Offset)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Product
	for rows.Next() {
		p, err := scanProductCard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Count returns the number of products matching the filter.
func (r *ProductRepo) Count(ctx context.Context, f ProductFilter) (int, error) {
	where, args := buildWhere(f)
	joinClause := ""
	if f.CategorySlug != "" {
		joinClause = " LEFT JOIN categories c ON c.id = p.category_id"
	}
	whereClause := ""
	if where != "" {
		whereClause = " WHERE " + where
	}
	var n int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM products p`+joinClause+whereClause, args...).Scan(&n)
	return n, err
}

func buildWhere(f ProductFilter) (string, []any) {
	var conds []string
	var args []any

	if !f.IncludeAll {
		conds = append(conds, "p.status = true")
	}
	if f.FeaturedOnly {
		conds = append(conds, "p.featured = true")
	}
	if f.CategorySlug != "" {
		args = append(args, f.CategorySlug)
		conds = append(conds, fmt.Sprintf("c.slug = $%d", len(args)))
	}
	if f.Query != "" {
		args = append(args, "%"+strings.ToLower(f.Query)+"%")
		conds = append(conds, fmt.Sprintf("(LOWER(p.name) LIKE $%d OR LOWER(p.description) LIKE $%d)", len(args), len(args)))
	}
	if f.MinPrice != nil {
		args = append(args, *f.MinPrice)
		conds = append(conds, fmt.Sprintf("p.price >= $%d", len(args)))
	}
	if f.MaxPrice != nil {
		args = append(args, *f.MaxPrice)
		conds = append(conds, fmt.Sprintf("p.price <= $%d", len(args)))
	}
	if f.Size != "" {
		args = append(args, f.Size)
		conds = append(conds, fmt.Sprintf(`EXISTS (SELECT 1 FROM product_variants pv WHERE pv.product_id = p.id AND pv.size = $%d)`, len(args)))
	}
	if f.InStock {
		conds = append(conds, "p.stock > 0")
	}
	return strings.Join(conds, " AND "), args
}

// GetBySlug loads a product with its images and variants.
func (r *ProductRepo) GetBySlug(ctx context.Context, slug string, onlyActive bool) (models.Product, error) {
	sql := `SELECT ` + productColumns + `,
	       COALESCE(c.name, '') AS category_name,
	       COALESCE(c.slug, '') AS category_slug
	FROM products p
	LEFT JOIN categories c ON c.id = p.category_id
	WHERE p.slug = $1`
	if onlyActive {
		sql += ` AND p.status = true`
	}

	row := r.pool.QueryRow(ctx, sql, slug)
	p, err := scanProduct(row)
	if err != nil {
		return p, err
	}

	images, err := r.ImagesForProduct(ctx, p.ID)
	if err != nil {
		return p, err
	}
	p.Images = images

	variants, err := r.VariantsForProduct(ctx, p.ID)
	if err != nil {
		return p, err
	}
	p.Variants = variants

	if len(images) > 0 {
		p.MainImage = images[0]
	}
	return p, nil
}

func (r *ProductRepo) GetByID(ctx context.Context, id int64) (models.Product, error) {
	return scanProduct(r.pool.QueryRow(ctx, `SELECT `+productColumns+`,
		COALESCE(c.name, '') AS category_name,
		COALESCE(c.slug, '') AS category_slug
		FROM products p LEFT JOIN categories c ON c.id = p.category_id
		WHERE p.id = $1`, id))
}

func (r *ProductRepo) ImagesForProduct(ctx context.Context, productID int64) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT image FROM product_images
		WHERE product_id = $1
		ORDER BY position ASC, id ASC`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *ProductRepo) VariantsForProduct(ctx context.Context, productID int64) ([]models.ProductVariant, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, product_id, size, color, stock FROM product_variants
		WHERE product_id = $1
		ORDER BY id ASC`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.ProductVariant
	for rows.Next() {
		var v models.ProductVariant
		if err := rows.Scan(&v.ID, &v.ProductID, &v.Size, &v.Color, &v.Stock); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// Related returns products from the same category (active only).
func (r *ProductRepo) Related(ctx context.Context, product models.Product, limit int) ([]models.Product, error) {
	sql := productCardSelect + `
		WHERE p.status = true AND p.category_id = $1 AND p.id <> $2
		ORDER BY RANDOM()
		LIMIT $3`
	rows, err := r.pool.Query(ctx, sql, product.CategoryID, product.ID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Product
	for rows.Next() {
		p, err := scanProductCard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Create inserts a product and returns its new id.
func (r *ProductRepo) Create(ctx context.Context, p models.Product) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO products (name, slug, description, price, compare_price, category_id, stock, sold, status, featured)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id`,
		p.Name, p.Slug, p.Description, p.Price, p.ComparePrice, p.CategoryID, p.Stock, p.Sold, p.Status, p.Featured,
	).Scan(&id)
	return id, err
}

func (r *ProductRepo) Update(ctx context.Context, p models.Product) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE products SET
			name = $2, slug = $3, description = $4, price = $5, compare_price = $6,
			category_id = $7, stock = $8, status = $9, featured = $10, updated_at = now()
		WHERE id = $1`,
		p.ID, p.Name, p.Slug, p.Description, p.Price, p.ComparePrice, p.CategoryID, p.Stock, p.Status, p.Featured,
	)
	return err
}

func (r *ProductRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	return err
}

// SlugExists reports whether another product uses the given slug.
func (r *ProductRepo) SlugExists(ctx context.Context, slug string, exceptID int64) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM products WHERE slug = $1 AND id <> $2)`,
		slug, exceptID,
	).Scan(&exists)
	return exists, err
}

// ReplaceImages clears and re-inserts the product images.
func (r *ProductRepo) ReplaceImages(ctx context.Context, productID int64, images []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM product_images WHERE product_id = $1`, productID); err != nil {
		return err
	}
	for i, u := range images {
		if _, err := tx.Exec(ctx, `
			INSERT INTO product_images (product_id, image, position) VALUES ($1, $2, $3)`,
			productID, u, i,
		); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ReplaceVariants clears and re-inserts product variants.
func (r *ProductRepo) ReplaceVariants(ctx context.Context, productID int64, variants []models.ProductVariant) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM product_variants WHERE product_id = $1`, productID); err != nil {
		return err
	}
	for _, v := range variants {
		if _, err := tx.Exec(ctx, `
			INSERT INTO product_variants (product_id, size, color, stock) VALUES ($1, $2, $3, $4)`,
			productID, v.Size, v.Color, v.Stock,
		); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// UpdateStock sets the total product stock.
func (r *ProductRepo) UpdateStock(ctx context.Context, productID int64, stock int) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE products SET stock = $2, updated_at = now() WHERE id = $1`, productID, stock)
	return err
}

// DecrementStock reduces the product stock after a sale.
func (r *ProductRepo) DecrementStock(ctx context.Context, productID int64, qty int) (int64, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE products SET stock = GREATEST(stock - $2, 0), updated_at = now()
		WHERE id = $1`, productID, qty)
	return tag.RowsAffected(), err
}

// DecrementVariantStock reduces a variant's stock after a sale.
func (r *ProductRepo) DecrementVariantStock(ctx context.Context, productID int64, size, color string, qty int) (int64, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE product_variants SET stock = GREATEST(stock - $2, 0)
		WHERE product_id = $1 AND size = $3 AND color = $4`,
		productID, qty, size, color)
	return tag.RowsAffected(), err
}

// DistinctSizes returns the sizes available across active products (for filters).
func (r *ProductRepo) DistinctSizes(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT pv.size FROM product_variants pv
		JOIN products p ON p.id = pv.product_id
		WHERE p.status = true AND pv.size <> ''
		ORDER BY pv.size`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// CountStats returns the total number of products.
func (r *ProductRepo) CountAll(ctx context.Context) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM products`).Scan(&n)
	return n, err
}

// LowStock returns products with stock below or equal to the threshold.
func (r *ProductRepo) LowStock(ctx context.Context, threshold int, limit int) ([]models.Product, error) {
	sql := productCardSelect + `
		WHERE p.stock <= $1
		ORDER BY p.stock ASC, p.name ASC`
	args := []any{threshold}
	if limit > 0 {
		sql += " LIMIT $2"
		args = append(args, limit)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Product
	for rows.Next() {
		p, err := scanProductCard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
