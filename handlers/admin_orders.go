package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// OrderStatuses is the list of valid order statuses.
var OrderStatuses = []string{"Pendente", "Confirmado", "Processando", "Enviado", "Entregue", "Cancelado"}

// AdminOrders lists orders, optionally filtered by status.
func (h *Handler) AdminOrders(c fiber.Ctx) error {
	status := strings.TrimSpace(c.Query("status"))
	orders, err := h.orders.List(c.Context(), 300, 0)
	if err != nil {
		return err
	}

	filtered := orders
	if status != "" {
		filtered = nil
		for _, o := range orders {
			if o.Status == status {
				filtered = append(filtered, o)
			}
		}
	}

	return h.renderAdmin(c, "admin/orders", fiber.Map{
		"Title":     "Pedidos",
		"ActiveNav": "orders",
		"Orders":    filtered,
		"Statuses":  OrderStatuses,
		"Status":    status,
	})
}

// AdminOrderDetail renders a single order with its items.
func (h *Handler) AdminOrderDetail(c fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	order, err := h.orders.GetByID(c.Context(), id)
	if err != nil {
		return c.Redirect().To("/admin/pedidos")
	}
	return h.renderAdmin(c, "admin/order_detail", fiber.Map{
		"Title":     "Pedido " + order.OrderNumber,
		"ActiveNav": "orders",
		"Order":     order,
		"Statuses":  OrderStatuses,
	})
}

// AdminOrderStatus updates an order status.
func (h *Handler) AdminOrderStatus(c fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	status := strings.TrimSpace(c.FormValue("status"))

	valid := false
	for _, s := range OrderStatuses {
		if s == status {
			valid = true
			break
		}
	}
	if !valid {
		return c.Redirect().With("error", "Status inválido.").To("/admin/pedidos/" + strconv.FormatInt(id, 10))
	}
	if err := h.orders.UpdateStatus(c.Context(), id, status); err != nil {
		return err
	}
	return c.Redirect().With("success", "Status atualizado para "+status+".").To("/admin/pedidos/" + strconv.FormatInt(id, 10))
}

// AdminOrderMarkPaid confirms the payment of an order manually
// (used for Wise transfers, cash on delivery and MCX confirmations).
func (h *Handler) AdminOrderMarkPaid(c fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	order, err := h.orders.GetByID(c.Context(), id)
	if err != nil {
		return c.Redirect().With("error", "Pedido não encontrado.").To("/admin/pedidos")
	}
	if order.PaymentStatus == "Pago" {
		return c.Redirect().With("info", "Este pedido já está pago.").To("/admin/pedidos/" + strconv.FormatInt(id, 10))
	}

	ref := strings.TrimSpace(c.FormValue("reference"))
	if ref == "" {
		ref = order.OrderNumber
	}
	if err := h.orders.MarkAsPaid(c.Context(), id, ref); err != nil {
		return err
	}
	return c.Redirect().With("success", "Pagamento registado para o pedido "+order.OrderNumber+".").
		To("/admin/pedidos/" + strconv.FormatInt(id, 10))
}

// AdminClients lists customers grouped by email.
func (h *Handler) AdminClients(c fiber.Ctx) error {
	clients, err := h.orders.Clients(c.Context(), 200)
	if err != nil {
		return err
	}
	return h.renderAdmin(c, "admin/clients", fiber.Map{
		"Title":     "Clientes",
		"ActiveNav": "clients",
		"Clients":   clients,
	})
}

// AdminStock lists products with low stock and allows quick updates.
func (h *Handler) AdminStock(c fiber.Ctx) error {
	lowStock, err := h.products.LowStock(c.Context(), h.cfg.LowStockLimit, 200)
	if err != nil {
		return err
	}
	return h.renderAdmin(c, "admin/stock", fiber.Map{
		"Title":     "Estoque",
		"ActiveNav": "stock",
		"Products":  lowStock,
		"Threshold": h.cfg.LowStockLimit,
	})
}

// AdminStockUpdate updates the total stock of a product.
func (h *Handler) AdminStockUpdate(c fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	stock, err := strconv.Atoi(c.FormValue("stock"))
	if err != nil || stock < 0 {
		return c.Redirect().With("error", "Estoque inválido.").To("/admin/estoque")
	}
	if err := h.products.UpdateStock(c.Context(), id, stock); err != nil {
		return err
	}
	return c.Redirect().With("success", "Estoque atualizado.").To("/admin/estoque")
}

// AdminNewsletter shows newsletter subscriptions.
func (h *Handler) AdminNewsletter(c fiber.Ctx) error {
	count, err := h.newsletter.Count(c.Context())
	if err != nil {
		return err
	}
	return h.renderAdmin(c, "admin/newsletter", fiber.Map{
		"Title":     "Newsletter",
		"ActiveNav": "newsletter",
		"Count":     count,
	})
}
