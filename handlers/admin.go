package handlers

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/claudiovictors/api/middleware"
	"github.com/claudiovictors/api/models"
	"github.com/claudiovictors/api/repositories"
	"github.com/claudiovictors/api/utils"
)

// AdminLogin renders the administrator login page.
func (h *Handler) AdminLogin(c fiber.Ctx) error {
	return c.Render("admin/login", fiber.Map{
		"StoreName": h.cfg.StoreName,
		"Year":      currentYear(),
		"Error":     "",
		"Email":     "",
	})
}

// AdminLoginPost authenticates an administrator.
func (h *Handler) AdminLoginPost(c fiber.Ctx) error {
	email := strings.TrimSpace(c.FormValue("email"))
	password := c.FormValue("password")

	admin, err := h.admins.GetByEmail(c.Context(), email)
	invalid := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !invalid {
		return err
	}
	if invalid || bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)) != nil {
		return c.Render("admin/login", fiber.Map{
			"StoreName": h.cfg.StoreName,
			"Year":      currentYear(),
			"Error":     "Credenciais inválidas.",
			"Email":     email,
		})
	}

	m := session.FromContext(c)
	if m != nil {
		m.Set(middleware.SessionKeyAdminID, admin.ID)
		m.Set("admin_name", admin.Name)
	}
	return c.Redirect().To("/admin")
}

// AdminLogout destroys the admin session.
func (h *Handler) AdminLogout(c fiber.Ctx) error {
	if m := session.FromContext(c); m != nil {
		_ = m.Destroy()
	}
	return c.Redirect().To("/admin/login")
}

// AdminDashboard renders the overview page.
func (h *Handler) AdminDashboard(c fiber.Ctx) error {
	ctx := c.Context()

	revenue, err := h.orders.RevenueTotal(ctx)
	if err != nil {
		return err
	}
	orderCount, err := h.orders.Count(ctx)
	if err != nil {
		return err
	}
	productCount, err := h.products.CountAll(ctx)
	if err != nil {
		return err
	}
	clientCount, err := h.orders.ClientCount(ctx)
	if err != nil {
		return err
	}
	revenueToday, err := h.orders.RevenueToday(ctx)
	if err != nil {
		return err
	}
	statusCounts, err := h.orders.StatusCounts(ctx)
	if err != nil {
		return err
	}
	paymentPending, err := h.orders.PaymentPendingCount(ctx)
	if err != nil {
		return err
	}
	lowStock, err := h.products.LowStock(ctx, h.cfg.LowStockLimit, 8)
	if err != nil {
		return err
	}
	recent, err := h.orders.List(ctx, 6, 0)
	if err != nil {
		return err
	}
	days, err := h.orders.OrdersLastDays(ctx, 7)
	if err != nil {
		return err
	}

	var dayMax float64
	for _, d := range days {
		if d.Total > dayMax {
			dayMax = d.Total
		}
	}
	if dayMax == 0 {
		dayMax = 1
	}

	// Build JSON data for Chart.js
	var dayLabels, dayValues, dayCounts []string
	for _, d := range days {
		dayLabels = append(dayLabels, d.Day.Format("02/01"))
		dayValues = append(dayValues, strconv.FormatFloat(d.Total, 'f', 0, 64))
		dayCounts = append(dayCounts, strconv.Itoa(d.Count))
	}
	dayLabelsJSON, _ := json.Marshal(dayLabels)
	dayValuesJSON, _ := json.Marshal(dayValues)
	dayCountsJSON, _ := json.Marshal(dayCounts)

	statusColors := map[string]string{
		"Pendente":    "#b8860b",
		"Confirmado":  "#4a6fa5",
		"Processando": "#8a6a3f",
		"Enviado":     "#5b7fa5",
		"Entregue":    "#2e7d50",
		"Cancelado":   "#c0392b",
	}
	var sLabels, sColors []string
	var sValues []int
	for _, s := range OrderStatuses {
		sLabels = append(sLabels, s)
		sValues = append(sValues, statusCounts[s])
		sColors = append(sColors, statusColors[s])
	}
	sLabelsJSON, _ := json.Marshal(sLabels)
	sValuesJSON, _ := json.Marshal(sValues)
	sColorsJSON, _ := json.Marshal(sColors)

	return h.renderAdmin(c, "admin/dashboard", fiber.Map{
		"Title":          "Dashboard",
		"ActiveNav":      "dashboard",
		"Revenue":        revenue,
		"RevenueToday":   revenueToday,
		"OrderCount":     orderCount,
		"ProductCount":   productCount,
		"ClientCount":    clientCount,
		"StatusCounts":   statusCounts,
		"StatusList":     OrderStatuses,
		"PaymentPending": paymentPending,
		"LowStock":       lowStock,
		"LowStockLimit":  h.cfg.LowStockLimit,
		"RecentOrders":   recent,
		"Days":           days,
		"DayMax":         dayMax,
		"DayLabelsJSON":  string(dayLabelsJSON),
		"DayValuesJSON":  string(dayValuesJSON),
		"DayCountsJSON":  string(dayCountsJSON),
		"SLabelsJSON":    string(sLabelsJSON),
		"SValuesJSON":    string(sValuesJSON),
		"SColorsJSON":    string(sColorsJSON),
	})
}

// AdminProducts lists all products.
func (h *Handler) AdminProducts(c fiber.Ctx) error {
	products, err := h.products.List(c.Context(), repositories.ProductFilter{
		IncludeAll: true,
		Sort:       "newest",
		Limit:      500,
	})
	if err != nil {
		return err
	}
	return h.renderAdmin(c, "admin/products", fiber.Map{
		"Title":     "Produtos",
		"ActiveNav": "products",
		"Products":  products,
	})
}

// AdminProductForm renders the create/edit product form.
func (h *Handler) AdminProductForm(c fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)

	product := models.Product{}
	isEdit := false
	if id > 0 {
		p, err := h.products.GetByID(c.Context(), id)
		if err != nil {
			return c.Redirect().To("/admin/produtos")
		}
		p.Images, _ = h.products.ImagesForProduct(c.Context(), id)
		p.Variants, _ = h.products.VariantsForProduct(c.Context(), id)
		product = p
		isEdit = true
	}

	categories, err := h.categories.All(c.Context())
	if err != nil {
		return err
	}

	return h.renderAdmin(c, "admin/product_form", fiber.Map{
		"Title":      titleForForm(isEdit, product.Name, "Novo produto"),
		"ActiveNav":  "products",
		"Product":    product,
		"IsEdit":     isEdit,
		"Categories": categories,
		"Errors":     fiber.Map{},
	})
}

// AdminProductSave handles create/update of a product.
func (h *Handler) AdminProductSave(c fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)

	name := strings.TrimSpace(c.FormValue("name"))
	description := strings.TrimSpace(c.FormValue("description"))
	slug := strings.TrimSpace(c.FormValue("slug"))
	price, errPrice := parsePrice(c.FormValue("price"))
	compare, errCompare := parsePrice(c.FormValue("compare_price"))
	stock, _ := strconv.Atoi(c.FormValue("stock"))
	status := c.FormValue("status") == "1"
	featured := c.FormValue("featured") == "1"

	var catID *int64
	if cid, err := strconv.ParseInt(c.FormValue("category_id"), 10, 64); err == nil && cid > 0 {
		catID = &cid
	}

	images := postStrings(c, "images")
	variants := parseVariants(c)

	errors := fiber.Map{}
	if name == "" {
		errors["name"] = "Informe o nome do produto."
	}
	if slug == "" {
		slug = utils.Slugify(name)
	}
	if slug == "" {
		errors["slug"] = "Informe um slug válido."
	}
	if errPrice != nil {
		errors["price"] = "Preço inválido."
	}
	if errCompare != nil {
		errors["compare_price"] = "Preço anterior inválido."
	}
	if stock < 0 {
		errors["stock"] = "Estoque inválido."
	}
	if len(errors) > 0 {
		product := models.Product{
			ID: id, Name: name, Slug: slug, Description: description,
			Price: price, ComparePrice: compare, CategoryID: catID,
			Stock: stock, Status: status, Featured: featured,
			Images: images, Variants: variants,
		}
		categories, _ := h.categories.All(c.Context())
		return h.renderAdmin(c, "admin/product_form", fiber.Map{
			"Title":      titleForForm(id > 0, name, "Novo produto"),
			"ActiveNav":  "products",
			"Product":    product,
			"IsEdit":     id > 0,
			"Categories": categories,
			"Errors":     errors,
		})
	}

	exists, err := h.products.SlugExists(c.Context(), slug, id)
	if err != nil {
		return err
	}
	if exists {
		errors["slug"] = "Já existe um produto com este slug."
		categories, _ := h.categories.All(c.Context())
		return h.renderAdmin(c, "admin/product_form", fiber.Map{
			"Title":      titleForForm(id > 0, name, "Novo produto"),
			"ActiveNav":  "products",
			"Product":    models.Product{ID: id, Name: name, Slug: slug, Description: description, Price: price, ComparePrice: compare, CategoryID: catID, Stock: stock, Status: status, Featured: featured, Images: images, Variants: variants},
			"IsEdit":     id > 0,
			"Categories": categories,
			"Errors":     errors,
		})
	}

	product := models.Product{
		ID: id, Name: name, Slug: slug, Description: description,
		Price: price, ComparePrice: compare, CategoryID: catID,
		Stock: stock, Status: status, Featured: featured,
	}

	if id > 0 {
		if err := h.products.Update(c.Context(), product); err != nil {
			return err
		}
	} else {
		id, err = h.products.Create(c.Context(), product)
		if err != nil {
			return err
		}
	}

	if err := h.products.ReplaceImages(c.Context(), id, images); err != nil {
		return err
	}
	if err := h.products.ReplaceVariants(c.Context(), id, variants); err != nil {
		return err
	}

	return c.Redirect().With("success", "Produto salvo com sucesso.").To("/admin/produtos")
}

// AdminProductDelete removes a product.
func (h *Handler) AdminProductDelete(c fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	if id > 0 {
		_ = h.products.Delete(c.Context(), id)
	}
	return c.Redirect().With("success", "Produto excluído.").To("/admin/produtos")
}

// AdminCategories lists all categories.
func (h *Handler) AdminCategories(c fiber.Ctx) error {
	categories, err := h.categories.All(c.Context())
	if err != nil {
		return err
	}
	return h.renderAdmin(c, "admin/categories", fiber.Map{
		"Title":      "Categorias",
		"ActiveNav":  "categories",
		"Categories": categories,
	})
}

// AdminCategoryForm renders the create/edit category form.
func (h *Handler) AdminCategoryForm(c fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	cat := models.Category{Status: true}
	if id > 0 {
		category, err := h.categories.GetByID(c.Context(), id)
		if err != nil {
			return c.Redirect().To("/admin/categorias")
		}
		cat = category
	}
	return h.renderAdmin(c, "admin/category_form", fiber.Map{
		"Title":     titleForForm(id > 0, cat.Name, "Nova categoria"),
		"ActiveNav": "categories",
		"Category":  cat,
		"IsEdit":    id > 0,
		"Errors":    fiber.Map{},
	})
}

// AdminCategorySave handles create/update of a category.
func (h *Handler) AdminCategorySave(c fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)

	name := strings.TrimSpace(c.FormValue("name"))
	description := strings.TrimSpace(c.FormValue("description"))
	image := strings.TrimSpace(c.FormValue("image"))
	slug := strings.TrimSpace(c.FormValue("slug"))
	status := c.FormValue("status") == "1"

	errors := fiber.Map{}
	if name == "" {
		errors["name"] = "Informe o nome da categoria."
	}
	if slug == "" {
		slug = utils.Slugify(name)
	}
	if slug == "" {
		errors["slug"] = "Informe um slug válido."
	}
	if len(errors) > 0 {
		return h.renderAdmin(c, "admin/category_form", fiber.Map{
			"Title":     titleForForm(id > 0, name, "Nova categoria"),
			"ActiveNav": "categories",
			"Category":  models.Category{ID: id, Name: name, Slug: slug, Description: description, Image: image, Status: status},
			"IsEdit":    id > 0,
			"Errors":    errors,
		})
	}

	exists, err := h.categories.SlugExists(c.Context(), slug, id)
	if err != nil {
		return err
	}
	if exists {
		errors["slug"] = "Já existe uma categoria com este slug."
		return h.renderAdmin(c, "admin/category_form", fiber.Map{
			"Title":     titleForForm(id > 0, name, "Nova categoria"),
			"ActiveNav": "categories",
			"Category":  models.Category{ID: id, Name: name, Slug: slug, Description: description, Image: image, Status: status},
			"IsEdit":    id > 0,
			"Errors":    errors,
		})
	}

	cat := models.Category{ID: id, Name: name, Slug: slug, Description: description, Image: image, Status: status}
	if id > 0 {
		err = h.categories.Update(c.Context(), cat)
	} else {
		_, err = h.categories.Create(c.Context(), cat)
	}
	if err != nil {
		return err
	}
	return c.Redirect().With("success", "Categoria salva.").To("/admin/categorias")
}

// AdminCategoryDelete removes a category.
func (h *Handler) AdminCategoryDelete(c fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	if id > 0 {
		_ = h.categories.Delete(c.Context(), id)
	}
	return c.Redirect().With("success", "Categoria excluída.").To("/admin/categorias")
}

// parseVariants reads size/color/stock rows from the product form.
func parseVariants(c fiber.Ctx) []models.ProductVariant {
	sizes := postStrings(c, "vsize")
	colors := postStrings(c, "vcolor")
	stocks := postInts(c, "vstock")

	var out []models.ProductVariant
	for i := range sizes {
		size := strings.TrimSpace(sizes[i])
		color := ""
		if i < len(colors) {
			color = strings.TrimSpace(colors[i])
		}
		stock := 0
		if i < len(stocks) {
			stock = stocks[i]
		}
		if size == "" && color == "" {
			continue
		}
		out = append(out, models.ProductVariant{Size: size, Color: color, Stock: stock})
	}
	return out
}

// postStrings reads all values posted under a key.
func postStrings(c fiber.Ctx, key string) []string {
	args := c.RequestCtx().PostArgs()
	vals := args.PeekMulti(key)
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		out = append(out, string(v))
	}
	return out
}

func postInts(c fiber.Ctx, key string) []int {
	args := c.RequestCtx().PostArgs()
	vals := args.PeekMulti(key)
	out := make([]int, 0, len(vals))
	for _, v := range vals {
		if n, err := strconv.Atoi(string(v)); err == nil {
			out = append(out, n)
		} else {
			out = append(out, 0)
		}
	}
	return out
}

func titleForForm(isEdit bool, name, fallback string) string {
	if isEdit && name != "" {
		return "Editar " + name
	}
	if isEdit {
		return "Editar"
	}
	return fallback
}

func currentYear() int {
	return time.Now().Year()
}
