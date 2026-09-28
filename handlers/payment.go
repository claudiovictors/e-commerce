package handlers

import (
	"bytes"
	"encoding/json"
	"io"

	"github.com/gofiber/fiber/v3"

	"github.com/claudiovictors/api/middleware"
	"github.com/claudiovictors/api/services"
)

// PaymentPage shows the payment instructions/simulation for an order.
func (h *Handler) PaymentPage(c fiber.Ctx) error {
	customerID := middleware.CurrentCustomer(c)
	number := c.Params("number")

	order, err := h.orders.GetByNumber(c.Context(), number)
	if err != nil {
		return c.Status(404).SendString("Pedido não encontrado")
	}
	if order.CustomerID == nil || *order.CustomerID != customerID {
		return c.Status(404).SendString("Pedido não encontrado")
	}

	// Cash orders are confirmed immediately.
	if order.PaymentMethod == services.PaymentCash {
		return c.Redirect().To("/checkout/sucesso/" + number)
	}
	// Already paid orders go straight to the confirmation page.
	if order.PaymentStatus == services.PaymentPaid {
		return c.Redirect().To("/checkout/sucesso/" + number)
	}

	data := fiber.Map{
		"Title":    "Pagamento — VESTRA",
		"MetaDesc": "Conclua o pagamento do seu pedido.",
		"Order":    order,
		"Method":   order.PaymentMethod,
		"Status":   order.PaymentStatus,
		"Sandbox":  h.payment.Sandbox(),
		"Wise":     h.payment.WiseDetails(order.OrderNumber),
		"Approved": order.PaymentStatus == services.PaymentPaid,
	}

	return h.renderStore(c, "storefront/payment", data)
}

// PaymentConfirm simulates a successful Multicaixa Express payment (sandbox).
// In production this is replaced by the MCX webhook callback.
func (h *Handler) PaymentConfirm(c fiber.Ctx) error {
	customerID := middleware.CurrentCustomer(c)
	number := c.Params("number")

	order, err := h.orders.GetByNumber(c.Context(), number)
	if err != nil {
		return c.Status(404).SendString("Pedido não encontrado")
	}
	if order.CustomerID == nil || *order.CustomerID != customerID {
		return c.Status(404).SendString("Pedido não encontrado")
	}
	if order.PaymentMethod != services.PaymentMCX {
		return c.Status(400).SendString("Pagamento não aplicável")
	}

	if err := h.orders.MarkAsPaid(c.Context(), order.ID, order.OrderNumber); err != nil {
		return err
	}

	return c.Redirect().With("success", "Pagamento confirmado. Obrigado!").To("/checkout/sucesso/" + number)
}

// PaymentAcknowledge records that a Wise transfer was initiated by the customer.
// The payment stays pending until the transfer is confirmed in the dashboard.
func (h *Handler) PaymentAcknowledge(c fiber.Ctx) error {
	customerID := middleware.CurrentCustomer(c)
	number := c.Params("number")

	order, err := h.orders.GetByNumber(c.Context(), number)
	if err != nil {
		return c.Status(404).SendString("Pedido não encontrado")
	}
	if order.CustomerID == nil || *order.CustomerID != customerID {
		return c.Status(404).SendString("Pedido não encontrado")
	}
	if order.PaymentMethod != services.PaymentWise {
		return c.Status(400).SendString("Ação não aplicável")
	}

	return c.Redirect().With("info", "Recebemos o seu aviso. Assim que a transferência for confirmada, o seu pedido será atualizado.").
		To("/checkout/sucesso/" + number)
}

// webhookPayload is the subset of the MCX callback used to confirm a payment.
// Adjust the fields to match the provider documentation for your merchant
// account before going to production.
type webhookPayload struct {
	Reference string `json:"reference"`
	Status    string `json:"status"`
	Result    string `json:"result"`
	Success   bool   `json:"success"`
}

// WebhookMCX receives the Multicaixa Express payment callback.
func (h *Handler) WebhookMCX(c fiber.Ctx) error {
	if h.payment.Sandbox() {
		// Sandbox mode does not use external callbacks.
		return c.Status(200).SendString("ok")
	}

	body, err := io.ReadAll(io.LimitReader(bytes.NewReader(c.Body()), 1<<20))
	if err != nil {
		return c.Status(400).SendString("bad body")
	}

	var p webhookPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return c.Status(400).SendString("bad json")
	}

	success := p.Success ||
		normalize(p.Status) == "paid" ||
		normalize(p.Status) == "success" ||
		normalize(p.Status) == "confirmed" ||
		normalize(p.Result) == "success"

	order, err := h.orders.GetByNumber(c.Context(), p.Reference)
	if err != nil {
		return c.Status(404).SendString("not found")
	}

	if success && order.PaymentStatus != services.PaymentPaid {
		if err := h.orders.MarkAsPaid(c.Context(), order.ID, p.Reference); err != nil {
			return err
		}
	}

	return c.Status(200).SendString("ok")
}

func normalize(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch >= 'A' && ch <= 'Z':
			out = append(out, ch+('a'-'A'))
		case ch >= 'a' && ch <= 'z':
			out = append(out, ch)
		}
	}
	return string(out)
}
