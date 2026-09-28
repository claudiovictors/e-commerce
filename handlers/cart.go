package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

// CartPage renders the cart.
func (h *Handler) CartPage(c fiber.Ctx) error {
	lines, subtotal, err := h.cart.Details(c.Context(), c)
	if err != nil {
		return err
	}

	shipping := h.checkout.ShippingFor(subtotal)
	total := subtotal + shipping

	return h.renderStore(c, "storefront/cart", fiber.Map{
		"Title":       "Carrinho — VESTRA",
		"MetaDesc":    "Revise os itens do seu carrinho.",
		"Lines":       lines,
		"Subtotal":    subtotal,
		"Shipping":    shipping,
		"Total":       total,
		"FreeShipMin": h.cfg.FreeShipMin,
	})
}

// CartAdd adds a product to the cart.
func (h *Handler) CartAdd(c fiber.Ctx) error {
	productID, _ := strconv.ParseInt(c.FormValue("product_id"), 10, 64)
	qty, _ := strconv.Atoi(c.FormValue("qty"))
	size := c.FormValue("size")
	color := c.FormValue("color")

	if err := h.cart.Add(c, productID, qty, size, color); err != nil {
		if isAjax(c) {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return redirectBack(c, "/carrinho")
	}

	if isAjax(c) {
		lines, subtotal, _ := h.cart.Details(c.Context(), c)
		shipping := h.checkout.ShippingFor(subtotal)
		return c.JSON(fiber.Map{
			"ok":        true,
			"count":     h.cart.Count(c),
			"subtotal":  subtotal,
			"total":     subtotal + shipping,
			"itemCount": len(lines),
		})
	}
	return c.Redirect().With("success", "Produto adicionado ao carrinho.").To("/carrinho")
}

// CartUpdate updates the quantity of a cart line.
func (h *Handler) CartUpdate(c fiber.Ctx) error {
	index, _ := strconv.Atoi(c.FormValue("index"))
	qty, _ := strconv.Atoi(c.FormValue("qty"))

	if err := h.cart.UpdateQuantity(c, index, qty); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	lines, subtotal, err := h.cart.Details(c.Context(), c)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "erro ao atualizar carrinho"})
	}
	shipping := h.checkout.ShippingFor(subtotal)

	if isAjax(c) {
		lineSubtotal := 0.0
		for i, l := range lines {
			if i == index {
				lineSubtotal = l.LineSubtotal
			}
		}
		return c.JSON(fiber.Map{
			"ok":            true,
			"count":         h.cart.Count(c),
			"subtotal":      subtotal,
			"shipping":      shipping,
			"total":         subtotal + shipping,
			"line_subtotal": lineSubtotal,
		})
	}
	return c.Redirect().To("/carrinho")
}

// CartRemove removes a line from the cart.
func (h *Handler) CartRemove(c fiber.Ctx) error {
	index, _ := strconv.Atoi(c.FormValue("index"))
	if err := h.cart.Remove(c, index); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if isAjax(c) {
		_, subtotal, _ := h.cart.Details(c.Context(), c)
		shipping := h.checkout.ShippingFor(subtotal)
		return c.JSON(fiber.Map{
			"ok":       true,
			"count":    h.cart.Count(c),
			"subtotal": subtotal,
			"shipping": shipping,
			"total":    subtotal + shipping,
		})
	}
	return c.Redirect().To("/carrinho")
}
