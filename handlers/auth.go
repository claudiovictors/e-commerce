package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"

	"github.com/claudiovictors/api/middleware"
)

// LoginPage renders the customer login form.
func (h *Handler) LoginPage(c fiber.Ctx) error {
	if middleware.CurrentCustomer(c) > 0 {
		return c.Redirect().To("/conta")
	}
	return h.renderStore(c, "storefront/login", fiber.Map{
		"Title":    "Entrar — VESTRA",
		"MetaDesc": "Aceda à sua conta VESTRA.",
		"Input":    fiber.Map{"email": ""},
		"Errors":   fiber.Map{},
		"Next":     c.Query("next", "/conta"),
	})
}

// Login authenticates a customer.
func (h *Handler) Login(c fiber.Ctx) error {
	email := strings.TrimSpace(c.FormValue("email"))
	password := c.FormValue("password")
	next := c.FormValue("next")
	if next == "" {
		next = "/conta"
	}

	customer, err := h.auth.Login(c.Context(), email, password)
	if err != nil {
		return h.renderStore(c, "storefront/login", fiber.Map{
			"Title":    "Entrar — VESTRA",
			"MetaDesc": "Aceda à sua conta VESTRA.",
			"Input":    fiber.Map{"email": email},
			"Errors":   fiber.Map{"general": "E-mail ou senha incorretos."},
			"Next":     next,
		})
	}

	m := session.FromContext(c)
	if m != nil {
		m.Set(middleware.SessionKeyCustomerID, customer.ID)
		m.Set(middleware.SessionKeyCustomerName, customer.Name)
	}

	if strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") {
		return c.Redirect().To(next)
	}
	return c.Redirect().To("/conta")
}

// RegisterPage renders the customer registration form.
func (h *Handler) RegisterPage(c fiber.Ctx) error {
	if middleware.CurrentCustomer(c) > 0 {
		return c.Redirect().To("/conta")
	}
	return h.renderStore(c, "storefront/register", fiber.Map{
		"Title":    "Criar conta — VESTRA",
		"MetaDesc": "Crie a sua conta VESTRA.",
		"Input":    fiber.Map{"name": "", "email": "", "phone": ""},
		"Errors":   fiber.Map{},
	})
}

// Register creates a new customer account and logs it in.
func (h *Handler) Register(c fiber.Ctx) error {
	customer, err, errs := h.auth.Register(c.Context(),
		c.FormValue("name"),
		c.FormValue("email"),
		c.FormValue("phone"),
		c.FormValue("password"),
	)
	if err != nil {
		return h.renderStore(c, "storefront/register", fiber.Map{
			"Title":    "Criar conta — VESTRA",
			"MetaDesc": "Crie a sua conta VESTRA.",
			"Input":    fiber.Map{"name": c.FormValue("name"), "email": c.FormValue("email"), "phone": c.FormValue("phone")},
			"Errors":   fiber.Map{"general": "Não foi possível criar a conta. Tente novamente."},
		})
	}
	if len(errs) > 0 {
		return h.renderStore(c, "storefront/register", fiber.Map{
			"Title":    "Criar conta — VESTRA",
			"MetaDesc": "Crie a sua conta VESTRA.",
			"Input":    fiber.Map{"name": c.FormValue("name"), "email": c.FormValue("email"), "phone": c.FormValue("phone")},
			"Errors":   toFiberMap(errs),
		})
	}

	m := session.FromContext(c)
	if m != nil {
		m.Set(middleware.SessionKeyCustomerID, customer.ID)
		m.Set(middleware.SessionKeyCustomerName, customer.Name)
	}

	return c.Redirect().With("success", "Conta criada com sucesso. Bem-vindo à VESTRA!").To("/conta")
}

// Logout ends the customer session.
func (h *Handler) Logout(c fiber.Ctx) error {
	m := session.FromContext(c)
	if m != nil {
		m.Delete(middleware.SessionKeyCustomerID)
		m.Delete(middleware.SessionKeyCustomerName)
	}
	return c.Redirect().With("info", "Sessão terminada.").To("/")
}

// AccountPage shows the customer profile and order history.
func (h *Handler) AccountPage(c fiber.Ctx) error {
	customerID := middleware.CurrentCustomer(c)
	customer, err := h.customers.GetByID(c.Context(), customerID)
	if err != nil {
		return err
	}

	orders, err := h.orders.ListByCustomer(c.Context(), customerID, 0)
	if err != nil {
		return err
	}

	return h.renderStore(c, "storefront/account", fiber.Map{
		"Title":    "A minha conta — VESTRA",
		"MetaDesc": "A sua conta VESTRA.",
		"Customer": customer,
		"Orders":   orders,
	})
}
