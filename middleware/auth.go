package middleware

import (
	"net/url"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
)

// SessionKeyAdminID is the session key that stores the logged admin id.
const SessionKeyAdminID = "admin_id"

// SessionKeyCustomerID is the session key that stores the logged customer id.
const SessionKeyCustomerID = "customer_id"

// SessionKeyCustomerName is the session key that stores the customer name.
const SessionKeyCustomerName = "customer_name"

// RequireAdmin protects admin routes; unauthenticated users are sent to login.
func RequireAdmin(c fiber.Ctx) error {
	m := session.FromContext(c)
	if m == nil || m.Get(SessionKeyAdminID) == nil {
		return c.Redirect().To("/admin/login")
	}
	return c.Next()
}

// RequireCustomer protects customer routes; guests are sent to the login page.
func RequireCustomer(c fiber.Ctx) error {
	m := session.FromContext(c)
	if m == nil || m.Get(SessionKeyCustomerID) == nil {
		next := url.QueryEscape(c.Path())
		return c.Redirect().With("info", "Entre na sua conta para continuar.").To("/entrar?next=" + next)
	}
	return c.Next()
}

// CurrentCustomer returns the logged customer id (0 when anonymous).
func CurrentCustomer(c fiber.Ctx) int64 {
	m := session.FromContext(c)
	if m == nil {
		return 0
	}
	if v, ok := m.Get(SessionKeyCustomerID).(int64); ok && v > 0 {
		return v
	}
	return 0
}
