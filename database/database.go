package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/claudiovictors/api/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect opens the PostgreSQL pool and verifies the connection.
func Connect(cfg *config.Config) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("database: create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: ping: %w", err)
	}

	log.Println("database: connected")
	return pool, nil
}

// Migrate creates all tables if they do not exist yet.
func Migrate(pool *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const schema = `
CREATE TABLE IF NOT EXISTS categories (
	id          SERIAL PRIMARY KEY,
	name        TEXT NOT NULL,
	slug        TEXT NOT NULL UNIQUE,
	description TEXT NOT NULL DEFAULT '',
	image       TEXT NOT NULL DEFAULT '',
	status      BOOLEAN NOT NULL DEFAULT true,
	created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS products (
	id            SERIAL PRIMARY KEY,
	name          TEXT NOT NULL,
	slug          TEXT NOT NULL UNIQUE,
	description   TEXT NOT NULL DEFAULT '',
	price         NUMERIC(10,2) NOT NULL DEFAULT 0,
	compare_price NUMERIC(10,2) NOT NULL DEFAULT 0,
	category_id   INT REFERENCES categories(id) ON DELETE SET NULL,
	stock         INT NOT NULL DEFAULT 0,
	sold          INT NOT NULL DEFAULT 0,
	status        BOOLEAN NOT NULL DEFAULT true,
	featured      BOOLEAN NOT NULL DEFAULT false,
	created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS product_images (
	id         SERIAL PRIMARY KEY,
	product_id INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
	image      TEXT NOT NULL,
	position   INT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS product_variants (
	id         SERIAL PRIMARY KEY,
	product_id INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
	size       TEXT NOT NULL DEFAULT '',
	color      TEXT NOT NULL DEFAULT '',
	stock      INT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS orders (
	id             SERIAL PRIMARY KEY,
	order_number   TEXT NOT NULL UNIQUE,
	customer_name  TEXT NOT NULL,
	customer_email TEXT NOT NULL,
	customer_phone TEXT NOT NULL DEFAULT '',
	address        TEXT NOT NULL DEFAULT '',
	city           TEXT NOT NULL DEFAULT '',
	province       TEXT NOT NULL DEFAULT '',
	country        TEXT NOT NULL DEFAULT '',
	subtotal       NUMERIC(10,2) NOT NULL DEFAULT 0,
	shipping       NUMERIC(10,2) NOT NULL DEFAULT 0,
	total          NUMERIC(10,2) NOT NULL DEFAULT 0,
	status         TEXT NOT NULL DEFAULT 'Pendente',
	created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS order_items (
	id           SERIAL PRIMARY KEY,
	order_id     INT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
	product_id   INT REFERENCES products(id) ON DELETE SET NULL,
	product_name TEXT NOT NULL DEFAULT '',
	quantity     INT NOT NULL DEFAULT 1,
	price        NUMERIC(10,2) NOT NULL DEFAULT 0,
	size         TEXT NOT NULL DEFAULT '',
	color        TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS customers (
	id            SERIAL PRIMARY KEY,
	name          TEXT NOT NULL,
	email         TEXT NOT NULL UNIQUE,
	phone         TEXT NOT NULL DEFAULT '',
	password_hash TEXT NOT NULL,
	created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS admins (
	id            SERIAL PRIMARY KEY,
	name          TEXT NOT NULL,
	email         TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS newsletters (
	id         SERIAL PRIMARY KEY,
	email      TEXT NOT NULL UNIQUE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE orders
	ADD COLUMN IF NOT EXISTS customer_id INT REFERENCES customers(id) ON DELETE SET NULL,
	ADD COLUMN IF NOT EXISTS payment_method TEXT NOT NULL DEFAULT '',
	ADD COLUMN IF NOT EXISTS payment_status TEXT NOT NULL DEFAULT 'Pendente',
	ADD COLUMN IF NOT EXISTS payment_reference TEXT NOT NULL DEFAULT '',
	ADD COLUMN IF NOT EXISTS paid_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_products_category ON products(category_id);
CREATE INDEX IF NOT EXISTS idx_products_slug ON products(slug);
CREATE INDEX IF NOT EXISTS idx_products_featured ON products(featured) WHERE featured = true;
CREATE INDEX IF NOT EXISTS idx_categories_slug ON categories(slug);
CREATE INDEX IF NOT EXISTS idx_product_images_product ON product_images(product_id);
CREATE INDEX IF NOT EXISTS idx_product_variants_product ON product_variants(product_id);
CREATE INDEX IF NOT EXISTS idx_orders_created ON orders(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_email ON orders(customer_email);
CREATE INDEX IF NOT EXISTS idx_orders_customer ON orders(customer_id);
CREATE INDEX IF NOT EXISTS idx_order_items_order ON order_items(order_id);

CREATE UNIQUE INDEX IF NOT EXISTS uq_product_images_position
	ON product_images(product_id, position);
CREATE UNIQUE INDEX IF NOT EXISTS uq_product_variants_size_color
	ON product_variants(product_id, size, color);
`

	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("database: migrate: %w", err)
	}

	log.Println("database: migrations applied")
	return nil
}
