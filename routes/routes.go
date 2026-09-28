package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"

	"github.com/claudiovictors/api/handlers"
	"github.com/claudiovictors/api/middleware"
)

// Register wires all routes of the application.
func Register(app *fiber.App, h *handlers.Handler) {
	app.Use("/static", static.New("./static", static.Config{ByteRange: true}))

	// ---------- Storefront ----------
	app.Get("/", h.Home)
	app.Get("/loja", h.Shop)
	app.Get("/categorias", h.CategoriesPage)
	app.Get("/categorias/:slug", h.CategoryPage)
	app.Get("/produto/:slug", h.ProductPage)
	app.Get("/sobre", h.About)
	app.Post("/newsletter", h.Newsletter)

	// Cart
	app.Get("/carrinho", h.CartPage)
	app.Post("/carrinho/adicionar", h.CartAdd)
	app.Post("/carrinho/atualizar", h.CartUpdate)
	app.Post("/carrinho/remover", h.CartRemove)

	// Customer account
	app.Get("/entrar", h.LoginPage)
	app.Post("/entrar", h.Login)
	app.Get("/registar", h.RegisterPage)
	app.Post("/registar", h.Register)
	app.Post("/sair", h.Logout)
	app.Get("/conta", middleware.RequireCustomer, h.AccountPage)

	// Checkout
	app.Get("/checkout", middleware.RequireCustomer, h.CheckoutPage)
	app.Post("/checkout", middleware.RequireCustomer, h.Checkout)
	app.Get("/checkout/sucesso/:number", h.CheckoutSuccess)

	// Payments
	app.Get("/checkout/pagar/:number", middleware.RequireCustomer, h.PaymentPage)
	app.Post("/checkout/pagar/:number/confirmar", middleware.RequireCustomer, h.PaymentConfirm)
	app.Post("/checkout/pagar/:number/avisar", middleware.RequireCustomer, h.PaymentAcknowledge)
	app.Post("/checkout/webhook/mcx", h.WebhookMCX)

	// ---------- Dashboard ----------
	admin := app.Group("/admin")
	admin.Get("/login", h.AdminLogin)
	admin.Post("/login", h.AdminLoginPost)
	admin.Post("/logout", middleware.RequireAdmin, h.AdminLogout)

	a := admin.Group("", middleware.RequireAdmin)
	a.Get("/", h.AdminDashboard)
	a.Get("/produtos", h.AdminProducts)
	a.Get("/produtos/novo", h.AdminProductForm)
	a.Get("/produtos/:id/editar", h.AdminProductForm)
	a.Post("/produtos/salvar", h.AdminProductSave)
	a.Post("/produtos/:id/salvar", h.AdminProductSave)
	a.Post("/produtos/:id/excluir", h.AdminProductDelete)
	a.Get("/categorias", h.AdminCategories)
	a.Get("/categorias/novo", h.AdminCategoryForm)
	a.Get("/categorias/:id/editar", h.AdminCategoryForm)
	a.Post("/categorias/salvar", h.AdminCategorySave)
	a.Post("/categorias/:id/salvar", h.AdminCategorySave)
	a.Post("/categorias/:id/excluir", h.AdminCategoryDelete)
	a.Get("/pedidos", h.AdminOrders)
	a.Get("/pedidos/:id", h.AdminOrderDetail)
	a.Post("/pedidos/:id/status", h.AdminOrderStatus)
	a.Post("/pedidos/:id/pagar", h.AdminOrderMarkPaid)
	a.Get("/clientes", h.AdminClients)
	a.Get("/estoque", h.AdminStock)
	a.Post("/estoque/:id", h.AdminStockUpdate)
	a.Get("/newsletter", h.AdminNewsletter)

	app.Use(func(c fiber.Ctx) error {
		return c.Status(404).SendString("Página não encontrada")
	})
}
