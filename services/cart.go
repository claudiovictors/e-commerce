package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/claudiovictors/api/models"
	"github.com/claudiovictors/api/repositories"
)

// CartCookie is the cookie name that stores the cart contents.
const CartCookie = "vestra_cart"

const maxCartItems = 25

// CartItem is a single line in the cart cookie.
type CartItem struct {
	ProductID int64  `json:"id"`
	Quantity  int    `json:"q"`
	Size      string `json:"size,omitempty"`
	Color     string `json:"color,omitempty"`
}

// CartService manages the customer cart stored in a cookie.
type CartService struct {
	products *repositories.ProductRepo
}

func NewCartService(products *repositories.ProductRepo) *CartService {
	return &CartService{products: products}
}

// Get reads the cart from the request cookie.
// In Fiber v3 cookies set during the current request are not yet visible
// through Ctx.Cookies, so we prefer a response cookie (set by this request)
// over the request cookie whenever one is present.
func (s *CartService) Get(c fiber.Ctx) []CartItem {
	raw := string(c.Response().Header.PeekCookie(CartCookie))
	if raw != "" {
		raw = strings.TrimPrefix(raw, CartCookie+"=")
		if i := strings.IndexByte(raw, ';'); i >= 0 {
			raw = raw[:i]
		}
	}
	if raw == "" {
		raw = c.Cookies(CartCookie)
	}
	if raw == "" {
		return nil
	}
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil
	}
	var items []CartItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil
	}
	// Keep only valid entries.
	var out []CartItem
	for _, it := range items {
		if it.ProductID > 0 && it.Quantity > 0 {
			out = append(out, it)
		}
	}
	return out
}

func (s *CartService) Count(c fiber.Ctx) int {
	n := 0
	for _, it := range s.Get(c) {
		n += it.Quantity
	}
	return n
}

func (s *CartService) set(c fiber.Ctx, items []CartItem) {
	data, err := json.Marshal(items)
	if err != nil {
		return
	}
	encoded := base64.RawURLEncoding.EncodeToString(data)
	c.Cookie(&fiber.Cookie{
		Name:     CartCookie,
		Value:    encoded,
		Path:     "/",
		MaxAge:   60 * 60 * 24 * 30,
		SameSite: "Lax",
		HTTPOnly: true,
	})
}

func (s *CartService) Clear(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     CartCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		SameSite: "Lax",
	})
}

// Add inserts (or merges) a product into the cart.
func (s *CartService) Add(c fiber.Ctx, productID int64, quantity int, size, color string) error {
	if quantity <= 0 {
		quantity = 1
	}
	if productID <= 0 {
		return errors.New("produto inválido")
	}

	items := s.Get(c)
	for i := range items {
		if items[i].ProductID == productID && items[i].Size == size && items[i].Color == color {
			items[i].Quantity += quantity
			if items[i].Quantity > 99 {
				items[i].Quantity = 99
			}
			s.set(c, items)
			return nil
		}
	}
	if len(items) >= maxCartItems {
		return errors.New("carrinho cheio")
	}
	items = append(items, CartItem{ProductID: productID, Quantity: quantity, Size: size, Color: color})
	s.set(c, items)
	return nil
}

func (s *CartService) UpdateQuantity(c fiber.Ctx, index int, quantity int) error {
	items := s.Get(c)
	if index < 0 || index >= len(items) {
		return errors.New("item não encontrado")
	}
	if quantity <= 0 {
		return s.Remove(c, index)
	}
	if quantity > 99 {
		quantity = 99
	}
	items[index].Quantity = quantity
	s.set(c, items)
	return nil
}

func (s *CartService) Remove(c fiber.Ctx, index int) error {
	items := s.Get(c)
	if index < 0 || index >= len(items) {
		return errors.New("item não encontrado")
	}
	items = append(items[:index], items[index+1:]...)
	s.set(c, items)
	return nil
}

// CartLine joins a cart item with live product data.
type CartLine struct {
	CartItem
	Product      models.Product
	LineSubtotal float64
}

// Details returns the cart lines with product information and totals.
func (s *CartService) Details(ctx context.Context, c fiber.Ctx) ([]CartLine, float64, error) {
	items := s.Get(c)
	if len(items) == 0 {
		return nil, 0, nil
	}

	var lines []CartLine
	var subtotal float64
	for _, it := range items {
		p, err := s.products.GetByID(ctx, it.ProductID)
		if err != nil || !p.Status {
			continue
		}
		line := CartLine{
			CartItem:     it,
			Product:      p,
			LineSubtotal: p.Price * float64(it.Quantity),
		}
		if p.MainImage == "" {
			imgs, _ := s.products.ImagesForProduct(ctx, p.ID)
			if len(imgs) > 0 {
				line.Product.MainImage = imgs[0]
			}
		}
		lines = append(lines, line)
		subtotal += line.LineSubtotal
	}
	return lines, subtotal, nil
}

// ProductIDs returns the unique product ids in the cart.
func (s *CartService) ProductIDs(c fiber.Ctx) []int64 {
	seen := map[int64]bool{}
	var out []int64
	for _, it := range s.Get(c) {
		if !seen[it.ProductID] {
			seen[it.ProductID] = true
			out = append(out, it.ProductID)
		}
	}
	return out
}

// CartSummary is the summary payload returned to the UI.
type CartSummary struct {
	Count    int
	Subtotal float64
	Items    []CartLine
}
