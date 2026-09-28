package handlers

import (
	"github.com/gofiber/fiber/v3"

	"github.com/claudiovictors/api/middleware"
	"github.com/claudiovictors/api/services"
)

// CheckoutPage renders the checkout form with the order summary.
func (h *Handler) CheckoutPage(c fiber.Ctx) error {
	if middleware.CurrentCustomer(c) == 0 {
		return c.Redirect().With("info", "Entre na sua conta para continuar com a compra.").To("/entrar")
	}

	lines, subtotal, err := h.cart.Details(c.Context(), c)
	if err != nil {
		return err
	}
	if len(lines) == 0 {
		return c.Redirect().To("/carrinho")
	}

	customer, err := h.customers.GetByID(c.Context(), middleware.CurrentCustomer(c))
	if err != nil {
		return err
	}

	shipping := h.checkout.ShippingFor(subtotal)
	total := subtotal + shipping

	return h.renderStore(c, "storefront/checkout", fiber.Map{
		"Title":         "Checkout — VESTRA",
		"MetaDesc":      "Finalize a sua compra.",
		"Lines":         lines,
		"Subtotal":      subtotal,
		"Shipping":      shipping,
		"Total":         total,
		"Errors":        fiber.Map{},
		"Input":         services.CheckoutInput{},
		"Countries":     countries,
		"Customer":      customer,
		"PaymentMethod": "",
		"Methods":       h.payment.Methods(),
	})
}

// Checkout handles the checkout form submission.
func (h *Handler) Checkout(c fiber.Ctx) error {
	customerID := middleware.CurrentCustomer(c)
	if customerID == 0 {
		return c.Redirect().With("info", "Entre na sua conta para continuar com a compra.").To("/entrar")
	}

	lines, subtotal, err := h.cart.Details(c.Context(), c)
	if err != nil {
		return err
	}
	if len(lines) == 0 {
		return c.Redirect().To("/carrinho")
	}

	customer, err := h.customers.GetByID(c.Context(), customerID)
	if err != nil {
		return err
	}

	payment := c.FormValue("payment")
	if payment == "" {
		payment = c.FormValue("payment_method")
	}
	if !h.payment.IsEnabled(payment) {
		payment = ""
	}

	input := services.CheckoutInput{
		CustomerID:    customerID,
		Name:          customer.Name,
		Email:         customer.Email,
		Phone:         customer.Phone,
		Address:       c.FormValue("address"),
		City:          c.FormValue("city"),
		Province:      c.FormValue("province"),
		Country:       c.FormValue("country"),
		PaymentMethod: payment,
	}

	renderErrors := func(errors fiber.Map) error {
		shipping := h.checkout.ShippingFor(subtotal)
		return h.renderStore(c, "storefront/checkout", fiber.Map{
			"Title":         "Checkout — VESTRA",
			"MetaDesc":      "Finalize a sua compra.",
			"Lines":         lines,
			"Subtotal":      subtotal,
			"Shipping":      shipping,
			"Total":         subtotal + shipping,
			"Errors":        errors,
			"Input":         input,
			"Countries":     countries,
			"Customer":      customer,
			"PaymentMethod": input.PaymentMethod,
			"Methods":       h.payment.Methods(),
		})
	}

	validation := input.Validate()
	if len(validation) > 0 {
		return renderErrors(toFiberMap(validation))
	}
	if input.PaymentMethod == "" {
		return renderErrors(fiber.Map{"payment": "Selecione um método de pagamento."})
	}

	order, err := h.checkout.PlaceOrder(c.Context(), c, input)
	if err != nil {
		return renderErrors(fiber.Map{"general": "Não foi possível concluir o pedido. Tente novamente."})
	}

	// Route to the payment flow.
	switch order.PaymentMethod {
	case services.PaymentMCX:
		result, err := h.payment.Start(c.Context(), order.PaymentMethod, services.PaymentRequest{
			OrderID:       order.ID,
			OrderNumber:   order.OrderNumber,
			Amount:        order.Total,
			Currency:      h.cfg.Currency,
			CustomerName:  order.CustomerName,
			CustomerPhone: order.CustomerPhone,
			CustomerEmail: order.CustomerEmail,
		})
		if err != nil {
			return renderErrors(fiber.Map{"general": "Não foi possível iniciar o pagamento. Tente novamente."})
		}
		if result.RedirectURL != "" {
			return c.Redirect().To(result.RedirectURL)
		}
		return c.Redirect().To("/checkout/pagar/" + order.OrderNumber)
	case services.PaymentWise:
		return c.Redirect().To("/checkout/pagar/" + order.OrderNumber)
	default:
		return c.Redirect().To("/checkout/sucesso/" + order.OrderNumber)
	}
}

// CheckoutSuccess shows the order confirmation page.
func (h *Handler) CheckoutSuccess(c fiber.Ctx) error {
	number := c.Params("number")
	order, err := h.orders.GetByNumber(c.Context(), number)
	if err != nil {
		return c.Status(404).SendString("Pedido não encontrado")
	}

	payment := fiber.Map{
		"Method":  order.PaymentMethod,
		"Status":  order.PaymentStatus,
		"Ref":     order.PaymentRef,
		"Wise":    h.payment.WiseDetails(order.OrderNumber),
		"Sandbox": h.payment.Sandbox(),
	}

	return h.renderStore(c, "storefront/checkout_success", fiber.Map{
		"Title":    "Pedido confirmado — VESTRA",
		"MetaDesc": "Obrigado pela sua compra na VESTRA.",
		"Order":    order,
		"Payment":  payment,
	})
}

var countries = []string{
	"Angola",
	"Portugal",
	"Brasil",
	"Moçambique",
	"Cabo Verde",
	"São Tomé e Príncipe",
	"Guiné-Bissau",
	"Timor-Leste",
	"Outro",
}
