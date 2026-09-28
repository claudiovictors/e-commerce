package handlers

import (
	"context"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"

	"github.com/claudiovictors/api/config"
	"github.com/claudiovictors/api/middleware"
	"github.com/claudiovictors/api/repositories"
	"github.com/claudiovictors/api/services"
)

// Handler bundles all dependencies used by the HTTP handlers.
type Handler struct {
	cfg        *config.Config
	categories *repositories.CategoryRepo
	products   *repositories.ProductRepo
	orders     *repositories.OrderRepo
	admins     *repositories.AdminRepo
	customers  *repositories.CustomerRepo
	newsletter *repositories.NewsletterRepo
	cart       *services.CartService
	checkout   *services.CheckoutService
	auth       *services.AuthService
	payment    *services.PaymentService

	navMu   sync.RWMutex
	navAt   time.Time
	navCats []repositories.CategoryCount
}

func New(
	cfg *config.Config,
	categories *repositories.CategoryRepo,
	products *repositories.ProductRepo,
	orders *repositories.OrderRepo,
	admins *repositories.AdminRepo,
	customers *repositories.CustomerRepo,
	newsletter *repositories.NewsletterRepo,
	cart *services.CartService,
	checkout *services.CheckoutService,
	auth *services.AuthService,
	payment *services.PaymentService,
) *Handler {
	return &Handler{
		cfg:        cfg,
		categories: categories,
		products:   products,
		orders:     orders,
		admins:     admins,
		customers:  customers,
		newsletter: newsletter,
		cart:       cart,
		checkout:   checkout,
		auth:       auth,
		payment:    payment,
	}
}

const navCacheTTL = 5 * time.Minute

// navCategories returns the active categories for the navbar, cached briefly.
func (h *Handler) navCategories(ctx context.Context) []repositories.CategoryCount {
	h.navMu.RLock()
	fresh := h.navCats != nil && time.Since(h.navAt) < navCacheTTL
	if fresh {
		out := h.navCats
		h.navMu.RUnlock()
		return out
	}
	h.navMu.RUnlock()

	h.navMu.Lock()
	defer h.navMu.Unlock()
	if h.navCats != nil && time.Since(h.navAt) < navCacheTTL {
		return h.navCats
	}

	cats, err := h.categories.ActiveWithCounts(ctx)
	if err != nil {
		return nil
	}
	h.navCats = cats
	h.navAt = time.Now()
	return cats
}

// storeCommon returns the data shared by every storefront page.
func (h *Handler) storeCommon(c fiber.Ctx) fiber.Map {
	customerID := middleware.CurrentCustomer(c)
	return fiber.Map{
		"StoreName":     h.cfg.StoreName,
		"Currency":      h.cfg.Currency,
		"Year":          time.Now().Year(),
		"CartCount":     h.cart.Count(c),
		"NavCategories": h.navCategories(c.Context()),
		"FlashError":    flashValue(c, "error"),
		"FlashSuccess":  flashValue(c, "success"),
		"FlashInfo":     flashValue(c, "info"),
		"CustomerID":    customerID,
		"CustomerName":  h.customerName(c),
	}
}

// customerName returns the logged customer name from the session.
func (h *Handler) customerName(c fiber.Ctx) string {
	m := session.FromContext(c)
	if m != nil {
		if v, ok := m.Get(middleware.SessionKeyCustomerName).(string); ok && v != "" {
			return v
		}
	}
	return ""
}

// renderStore renders a storefront page with the shared layout.
func (h *Handler) renderStore(c fiber.Ctx, name string, data fiber.Map) error {
	common := h.storeCommon(c)
	for k, v := range data {
		common[k] = v
	}
	return c.Render(name, common, "layouts/store")
}

// adminCommon returns data shared by dashboard pages.
func (h *Handler) adminCommon(c fiber.Ctx) fiber.Map {
	return fiber.Map{
		"StoreName":    h.cfg.StoreName,
		"Currency":     h.cfg.Currency,
		"Year":         time.Now().Year(),
		"AdminName":    h.adminName(c),
		"FlashError":   flashValue(c, "error"),
		"FlashSuccess": flashValue(c, "success"),
		"ActiveNav":    "",
	}
}

func (h *Handler) adminName(c fiber.Ctx) string {
	if m := session.FromContext(c); m != nil {
		if v, ok := m.Get("admin_name").(string); ok && v != "" {
			return v
		}
	}
	return "Administrador"
}

func (h *Handler) renderAdmin(c fiber.Ctx, name string, data fiber.Map) error {
	common := h.adminCommon(c)
	for k, v := range data {
		common[k] = v
	}
	return c.Render(name, common, "layouts/admin")
}

// flashValue reads and consumes a flash message of the given key.
func flashValue(c fiber.Ctx, key string) string {
	msg := c.Redirect().Message(key)
	return msg.Value
}

// toFiberMap converts a map[string]string (validation errors) to fiber.Map.
func toFiberMap(in map[string]string) fiber.Map {
	out := make(fiber.Map, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

var _ = context.Background
