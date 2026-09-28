package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/claudiovictors/api/models"
)

// OrderRepo handles persistence for orders.
type OrderRepo struct {
	pool *pgxpool.Pool
}

func NewOrderRepo(pool *pgxpool.Pool) *OrderRepo {
	return &OrderRepo{pool: pool}
}

func scanOrder(row pgxRow) (models.Order, error) {
	var o models.Order
	err := row.Scan(
		&o.ID, &o.OrderNumber, &o.CustomerID, &o.CustomerName, &o.CustomerEmail, &o.CustomerPhone,
		&o.Address, &o.City, &o.Province, &o.Country,
		&o.Subtotal, &o.Shipping, &o.Total, &o.Status,
		&o.PaymentMethod, &o.PaymentStatus, &o.PaymentRef, &o.PaidAt, &o.CreatedAt,
	)
	return o, err
}

const orderColumns = `id, order_number, customer_id, customer_name, customer_email, customer_phone,
	address, city, province, country, subtotal, shipping, total, status,
	payment_method, payment_status, payment_reference, paid_at, created_at`

// Create inserts an order with its items inside a transaction.
func (r *OrderRepo) Create(ctx context.Context, o models.Order) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO orders (order_number, customer_id, customer_name, customer_email, customer_phone,
			address, city, province, country, subtotal, shipping, total, status,
			payment_method, payment_status, payment_reference)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id`,
		o.OrderNumber, o.CustomerID, o.CustomerName, o.CustomerEmail, o.CustomerPhone,
		o.Address, o.City, o.Province, o.Country,
		o.Subtotal, o.Shipping, o.Total, o.Status,
		o.PaymentMethod, o.PaymentStatus, o.PaymentRef,
	).Scan(&id)
	if err != nil {
		return 0, err
	}

	for _, item := range o.Items {
		_, err = tx.Exec(ctx, `
			INSERT INTO order_items (order_id, product_id, product_name, quantity, price, size, color)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			id, item.ProductID, item.ProductName, item.Quantity, item.Price, item.Size, item.Color,
		)
		if err != nil {
			return 0, err
		}
		// Increment sold counter.
		_, _ = tx.Exec(ctx, `UPDATE products SET sold = sold + $2 WHERE id = $1`, item.ProductID, item.Quantity)
	}

	return id, tx.Commit(ctx)
}

// List returns recent orders, newest first.
func (r *OrderRepo) List(ctx context.Context, limit, offset int) ([]models.Order, error) {
	sql := `SELECT ` + orderColumns + ` FROM orders ORDER BY created_at DESC, id DESC`
	if limit > 0 {
		sql += fmt.Sprintf(" LIMIT %d", limit)
	}
	if offset > 0 {
		sql += fmt.Sprintf(" OFFSET %d", offset)
	}
	rows, err := r.pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Order
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (r *OrderRepo) Count(ctx context.Context) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM orders`).Scan(&n)
	return n, err
}

// PaymentPendingCount returns orders still awaiting payment confirmation.
func (r *OrderRepo) PaymentPendingCount(ctx context.Context) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM orders
		WHERE payment_status <> 'Pago' AND status <> 'Cancelado'`).Scan(&n)
	return n, err
}

func (r *OrderRepo) GetByID(ctx context.Context, id int64) (models.Order, error) {
	o, err := scanOrder(r.pool.QueryRow(ctx, `SELECT `+orderColumns+` FROM orders WHERE id = $1`, id))
	if err != nil {
		return o, err
	}
	o.Items, err = r.ItemsForOrder(ctx, id)
	return o, err
}

func (r *OrderRepo) GetByNumber(ctx context.Context, number string) (models.Order, error) {
	o, err := scanOrder(r.pool.QueryRow(ctx, `SELECT `+orderColumns+` FROM orders WHERE order_number = $1`, number))
	if err != nil {
		return o, err
	}
	o.Items, err = r.ItemsForOrder(ctx, o.ID)
	return o, err
}

func (r *OrderRepo) ItemsForOrder(ctx context.Context, orderID int64) ([]models.OrderItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, order_id, product_id, product_name, quantity, price, size, color
		FROM order_items WHERE order_id = $1 ORDER BY id`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.OrderItem
	for rows.Next() {
		var it models.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.ProductName, &it.Quantity, &it.Price, &it.Size, &it.Color); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *OrderRepo) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.pool.Exec(ctx, `UPDATE orders SET status = $2 WHERE id = $1`, id, status)
	return err
}

// MarkAsPaid records a successful payment for an order.
func (r *OrderRepo) MarkAsPaid(ctx context.Context, id int64, paymentRef string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE orders
		SET payment_status = 'Pago', payment_reference = $2, paid_at = now()
		WHERE id = $1`, id, paymentRef)
	return err
}

// ListByCustomer returns the orders of a customer, newest first.
func (r *OrderRepo) ListByCustomer(ctx context.Context, customerID int64, limit int) ([]models.Order, error) {
	sql := `SELECT ` + orderColumns + ` FROM orders WHERE customer_id = $1 ORDER BY created_at DESC, id DESC`
	if limit > 0 {
		sql += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := r.pool.Query(ctx, sql, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Order
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// StatusCounts returns the number of orders per status.
func (r *OrderRepo) StatusCounts(ctx context.Context) (map[string]int, error) {
	rows, err := r.pool.Query(ctx, `SELECT status, COUNT(*) FROM orders GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]int{}
	for rows.Next() {
		var s string
		var n int
		if err := rows.Scan(&s, &n); err != nil {
			return nil, err
		}
		out[s] = n
	}
	return out, rows.Err()
}

// RevenueTotal returns the sum of order totals (excluding cancelled orders).
func (r *OrderRepo) RevenueTotal(ctx context.Context) (float64, error) {
	var v float64
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(total), 0) FROM orders WHERE status <> 'Cancelado'`).Scan(&v)
	return v, err
}

// RevenueToday returns revenue from orders created today.
func (r *OrderRepo) RevenueToday(ctx context.Context) (float64, error) {
	var v float64
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(total), 0) FROM orders
		WHERE status <> 'Cancelado' AND created_at::date = CURRENT_DATE`).Scan(&v)
	return v, err
}

// DaySummary aggregates revenue and order count for a single day.
type DaySummary struct {
	Day   time.Time
	Total float64
	Count int
}

// OrdersLastDays returns daily revenue for the last n days (oldest first).
func (r *OrderRepo) OrdersLastDays(ctx context.Context, days int) ([]DaySummary, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT d.day, COALESCE(SUM(o.total) FILTER (WHERE o.status <> 'Cancelado'), 0) AS total,
		       COUNT(o.id) FILTER (WHERE o.status <> 'Cancelado') AS count
		FROM generate_series(CURRENT_DATE - ($1 - 1), CURRENT_DATE, interval '1 day') AS d(day)
		LEFT JOIN orders o ON o.created_at::date = d.day
		GROUP BY d.day
		ORDER BY d.day ASC`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []DaySummary
	for rows.Next() {
		var x DaySummary
		if err := rows.Scan(&x.Day, &x.Total, &x.Count); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// Client is a customer derived from their orders.
type Client struct {
	Email    string
	Name     string
	Phone    string
	City     string
	Orders   int
	Total    float64
	LastDate time.Time
}

// Clients returns the list of customers grouped by email.
func (r *OrderRepo) Clients(ctx context.Context, limit int) ([]Client, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT customer_email,
		       (ARRAY_AGG(customer_name ORDER BY id DESC))[1] AS name,
		       (ARRAY_AGG(customer_phone ORDER BY id DESC))[1] AS phone,
		       (ARRAY_AGG(city ORDER BY id DESC))[1] AS city,
		       COUNT(*) AS orders,
		       COALESCE(SUM(total), 0) AS total,
		       MAX(created_at) AS last_date
		FROM orders
		GROUP BY customer_email
		ORDER BY last_date DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Client
	for rows.Next() {
		var cl Client
		if err := rows.Scan(&cl.Email, &cl.Name, &cl.Phone, &cl.City, &cl.Orders, &cl.Total, &cl.LastDate); err != nil {
			return nil, err
		}
		out = append(out, cl)
	}
	return out, rows.Err()
}

func (r *OrderRepo) ClientCount(ctx context.Context) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(DISTINCT customer_email) FROM orders`).Scan(&n)
	return n, err
}
