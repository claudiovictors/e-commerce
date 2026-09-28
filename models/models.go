package models

import "time"

// Category represents a product category.
type Category struct {
	ID          int64
	Name        string
	Slug        string
	Description string
	Image       string
	Status      bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Product represents a product in the storefront.
type Product struct {
	ID           int64
	Name         string
	Slug         string
	Description  string
	Price        float64
	ComparePrice float64
	CategoryID   *int64
	Stock        int
	Sold         int
	Status       bool
	Featured     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time

	// Joined / computed fields used by the storefront.
	CategoryName string
	CategorySlug string
	MainImage    string
	Images       []string
	Variants     []ProductVariant
}

// ProductImage is a single image attached to a product.
type ProductImage struct {
	ID        int64
	ProductID int64
	Image     string
	Position  int
}

// ProductVariant is a size/color combination with its own stock.
type ProductVariant struct {
	ID        int64
	ProductID int64
	Size      string
	Color     string
	Stock     int
}

// Order represents a customer order.
type Order struct {
	ID            int64
	OrderNumber   string
	CustomerID    *int64
	CustomerName  string
	CustomerEmail string
	CustomerPhone string
	Address       string
	City          string
	Province      string
	Country       string
	Subtotal      float64
	Shipping      float64
	Total         float64
	Status        string
	PaymentMethod string
	PaymentStatus string
	PaymentRef    string
	PaidAt        *time.Time
	CreatedAt     time.Time
	Items         []OrderItem
}

// OrderItem is a line item inside an order.
type OrderItem struct {
	ID          int64
	OrderID     int64
	ProductID   *int64
	ProductName string
	Quantity    int
	Price       float64
	Size        string
	Color       string
}

// Admin is an administrator account for the dashboard.
type Admin struct {
	ID           int64
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

// Customer is a registered storefront account.
type Customer struct {
	ID        int64
	Name      string
	Email     string
	Phone     string
	Password  string // plain text, only used transiently when registering
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Newsletter is a subscribed email address.
type Newsletter struct {
	ID        int64
	Email     string
	CreatedAt time.Time
}
