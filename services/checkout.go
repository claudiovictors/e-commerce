package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/claudiovictors/api/config"
	"github.com/claudiovictors/api/models"
	"github.com/claudiovictors/api/repositories"
)

// CheckoutInput holds the customer data submitted in the checkout form.
type CheckoutInput struct {
	Name          string
	Email         string
	Phone         string
	Address       string
	City          string
	Province      string
	Country       string
	CustomerID    int64
	PaymentMethod string
}

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// Validate checks required fields and returns user-facing errors.
func (in *CheckoutInput) Validate() map[string]string {
	errs := map[string]string{}
	clean := func(s string) string { return strings.TrimSpace(s) }

	in.Name = clean(in.Name)
	in.Email = clean(in.Email)
	in.Phone = clean(in.Phone)
	in.Address = clean(in.Address)
	in.City = clean(in.City)
	in.Province = clean(in.Province)
	in.Country = clean(in.Country)

	if in.Name == "" {
		errs["name"] = "Informe o seu nome completo."
	}
	if in.Email == "" {
		errs["email"] = "Informe o seu e-mail."
	} else if !emailRe.MatchString(in.Email) {
		errs["email"] = "Informe um e-mail válido."
	}
	if in.Phone == "" {
		errs["phone"] = "Informe o seu telefone."
	}
	if in.Address == "" {
		errs["address"] = "Informe o endereço."
	}
	if in.City == "" {
		errs["city"] = "Informe a cidade."
	}
	if in.Country == "" {
		errs["country"] = "Informe o país."
	}
	return errs
}

// CheckoutService places customer orders.
type CheckoutService struct {
	orders   *repositories.OrderRepo
	products *repositories.ProductRepo
	cart     *CartService
	cfg      *config.Config
}

func NewCheckoutService(orders *repositories.OrderRepo, products *repositories.ProductRepo, cart *CartService, cfg *config.Config) *CheckoutService {
	return &CheckoutService{orders: orders, products: products, cart: cart, cfg: cfg}
}

// ShippingFor returns the shipping cost for a given subtotal.
func (s *CheckoutService) ShippingFor(subtotal float64) float64 {
	if subtotal >= s.cfg.FreeShipMin {
		return 0
	}
	return s.cfg.ShippingPrice
}

// PlaceOrder validates the cart, persists the order and clears the cart.
func (s *CheckoutService) PlaceOrder(ctx context.Context, c fiber.Ctx, in CheckoutInput) (models.Order, error) {
	lines, subtotal, err := s.cart.Details(ctx, c)
	if err != nil {
		return models.Order{}, err
	}
	if len(lines) == 0 {
		return models.Order{}, errors.New("o carrinho está vazio")
	}
	if in.CustomerID == 0 {
		return models.Order{}, errors.New("é preciso iniciar sessão para finalizar a compra")
	}
	if in.PaymentMethod == "" {
		return models.Order{}, errors.New("selecione um método de pagamento")
	}

	shipping := s.ShippingFor(subtotal)
	total := subtotal + shipping

	order := models.Order{
		OrderNumber:   newOrderNumber(),
		CustomerID:    &in.CustomerID,
		CustomerName:  in.Name,
		CustomerEmail: in.Email,
		CustomerPhone: in.Phone,
		Address:       in.Address,
		City:          in.City,
		Province:      in.Province,
		Country:       in.Country,
		Subtotal:      math.Round(subtotal*100) / 100,
		Shipping:      shipping,
		Total:         math.Round(total*100) / 100,
		Status:        "Pendente",
		PaymentMethod: in.PaymentMethod,
		PaymentStatus: PaymentPending,
		PaymentRef:    "",
	}

	for _, line := range lines {
		pid := line.Product.ID
		order.Items = append(order.Items, models.OrderItem{
			ProductID:   &pid,
			ProductName: line.Product.Name,
			Quantity:    line.Quantity,
			Price:       line.Product.Price,
			Size:        line.Size,
			Color:       line.Color,
		})
	}

	if _, err := s.orders.Create(ctx, order); err != nil {
		return models.Order{}, fmt.Errorf("checkout: %w", err)
	}

	// Decrement stock for each item.
	for _, line := range lines {
		q := line.Quantity
		_, _ = s.products.DecrementStock(ctx, line.Product.ID, q)
		if line.Size != "" || line.Color != "" {
			_, _ = s.products.DecrementVariantStock(ctx, line.Product.ID, line.Size, line.Color, q)
		}
	}

	s.cart.Clear(c)
	order.Subtotal = math.Round(subtotal*100) / 100
	order.Shipping = shipping
	order.Total = math.Round(total*100) / 100
	return order, nil
}

// newOrderNumber generates a short unique order reference.
func newOrderNumber() string {
	var buf [3]byte
	_, _ = rand.Read(buf[:])
	ts := time.Now()
	return fmt.Sprintf("VST-%04d%02d%02d-%04d", ts.Year(), int(ts.Month()), ts.Day(), 1000+int(buf[0])%9000)
}
