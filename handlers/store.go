package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/claudiovictors/api/models"
	"github.com/claudiovictors/api/repositories"
)

const productsPerPage = 12

// Home renders the storefront home page.
func (h *Handler) Home(c fiber.Ctx) error {
	ctx := c.Context()

	featured, err := h.products.List(ctx, repositories.ProductFilter{
		FeaturedOnly: true,
		Limit:        8,
	})
	if err != nil {
		return err
	}

	categories, err := h.categories.ActiveWithCounts(ctx)
	if err != nil {
		return err
	}

	heroImg := "https://images.unsplash.com/photo-1520975954732-35dd22299614?q=80&w=1800&auto=format&fit=crop"
	bannerImg := "https://images.unsplash.com/photo-1567401893414-76b7b1e5a7a5?q=80&w=1800&auto=format&fit=crop"

	return h.renderStore(c, "storefront/home", fiber.Map{
		"Title":       "VESTRA — Moda masculina essencial",
		"MetaDesc":    "T-shirts, tênis e bonés com design limpo e qualidade premium. Estilo que fala por você.",
		"Featured":    featured,
		"Categories":  categories,
		"HeroImage":   heroImg,
		"BannerImage": bannerImg,
	})
}

// Shop renders the product listing with filters.
func (h *Handler) Shop(c fiber.Ctx) error {
	ctx := c.Context()

	f, err := parseShopFilter(c)
	if err != nil {
		return err
	}

	products, err := h.products.List(ctx, f)
	if err != nil {
		return err
	}
	total, err := h.products.Count(ctx, f)
	if err != nil {
		return err
	}

	page := max(1, f.Offset/productsPerPage+1)
	totalPages := (total + productsPerPage - 1) / productsPerPage
	if totalPages == 0 {
		totalPages = 1
	}

	categories, err := h.categories.ActiveWithCounts(ctx)
	if err != nil {
		return err
	}
	sizes, err := h.products.DistinctSizes(ctx)
	if err != nil {
		return err
	}

	minVal, maxVal := "", ""
	if f.MinPrice != nil {
		minVal = strconv.FormatFloat(*f.MinPrice, 'f', 0, 64)
	}
	if f.MaxPrice != nil {
		maxVal = strconv.FormatFloat(*f.MaxPrice, 'f', 0, 64)
	}

	pagination := buildPagination(c, page, totalPages)

	return h.renderStore(c, "storefront/shop", fiber.Map{
		"Title":       "Loja — VESTRA",
		"MetaDesc":    "Explore a coleção VESTRA: T-shirts, tênis e bonés com qualidade premium.",
		"Products":    products,
		"Total":       total,
		"Page":        page,
		"TotalPages":  totalPages,
		"Categories":  categories,
		"Sizes":       sizes,
		"Filter":      f,
		"FilterQuery": c.Request().URI().QueryArgs().String(),
		"Q":           f.Query,
		"Cat":         f.CategorySlug,
		"Sort":        f.Sort,
		"SizeSel":     f.Size,
		"InStockChk":  f.InStock,
		"MinVal":      minVal,
		"MaxVal":      maxVal,
		"Pagination":  pagination,
	})
}

type pageLink struct {
	Number  int
	URL     string
	Current bool
}

// buildPagination creates page links preserving the current query string.
func buildPagination(c fiber.Ctx, page, totalPages int) []pageLink {
	var links []pageLink
	start := max(1, page-2)
	end := min(totalPages, page+2)
	if totalPages > 1 {
		for p := start; p <= end; p++ {
			url := "/loja?" + c.Request().URI().QueryArgs().String()
			if p == 1 {
				url = stripQueryParam(url, "page")
			} else {
				url = setQueryParam(url, "page", strconv.Itoa(p))
			}
			links = append(links, pageLink{Number: p, URL: url, Current: p == page})
		}
	}
	return links
}

func stripQueryParam(url, key string) string {
	parts := strings.Split(url, "?")
	if len(parts) < 2 {
		return url
	}
	var kept []string
	for _, kv := range strings.Split(parts[1], "&") {
		k := strings.SplitN(kv, "=", 2)[0]
		if k != key {
			kept = append(kept, kv)
		}
	}
	if len(kept) == 0 {
		return parts[0]
	}
	return parts[0] + "?" + strings.Join(kept, "&")
}

func setQueryParam(url, key, value string) string {
	base := url
	q := ""
	if i := strings.IndexByte(url, '?'); i >= 0 {
		base = url[:i]
		q = url[i+1:]
	}
	var parts []string
	if q != "" {
		for _, kv := range strings.Split(q, "&") {
			k := strings.SplitN(kv, "=", 2)[0]
			if k != key {
				parts = append(parts, kv)
			}
		}
	}
	parts = append(parts, key+"="+value)
	return base + "?" + strings.Join(parts, "&")
}

func parseShopFilter(c fiber.Ctx) (repositories.ProductFilter, error) {
	f := repositories.ProductFilter{
		CategorySlug: strings.TrimSpace(c.Query("cat")),
		Query:        strings.TrimSpace(c.Query("q")),
		Sort:         c.Query("sort", "newest"),
		Size:         strings.TrimSpace(c.Query("size")),
		Limit:        productsPerPage,
	}

	if minRaw := c.Query("min"); minRaw != "" {
		v, err := parsePrice(minRaw)
		if err != nil {
			return f, err
		}
		f.MinPrice = &v
	}
	if maxRaw := c.Query("max"); maxRaw != "" {
		v, err := parsePrice(maxRaw)
		if err != nil {
			return f, err
		}
		f.MaxPrice = &v
	}
	if strings.EqualFold(c.Query("in_stock"), "1") {
		f.InStock = true
	}

	page := 1
	if p, err := strconv.Atoi(c.Query("page", "1")); err == nil && p > 1 {
		page = p
	}
	f.Offset = (page - 1) * productsPerPage

	switch f.Sort {
	case "newest", "price_asc", "price_desc", "bestsellers":
	default:
		f.Sort = "newest"
	}
	return f, nil
}

// parsePrice converts "12500" or "12.500" into a float.
func parsePrice(raw string) (float64, error) {
	clean := strings.ReplaceAll(strings.TrimSpace(raw), ".", "")
	clean = strings.ReplaceAll(clean, ",", ".")
	v, err := strconv.ParseFloat(clean, 64)
	return v, err
}

// CategoryPage renders a single category listing.
func (h *Handler) CategoryPage(c fiber.Ctx) error {
	ctx := c.Context()
	slug := c.Params("slug")

	cat, err := h.categories.GetBySlug(ctx, slug)
	if err != nil {
		return c.Status(404).SendString("Categoria não encontrada")
	}

	f := repositories.ProductFilter{CategorySlug: slug, Limit: productsPerPage}
	if s := c.Query("sort"); s != "" {
		f.Sort = s
	}
	products, err := h.products.List(ctx, f)
	if err != nil {
		return err
	}

	categories, err := h.categories.ActiveWithCounts(ctx)
	if err != nil {
		return err
	}

	return h.renderStore(c, "storefront/category", fiber.Map{
		"Title":      cat.Name + " — VESTRA",
		"MetaDesc":   cat.Description,
		"Category":   cat,
		"Products":   products,
		"Categories": categories,
		"Filter":     f,
	})
}

// CategoriesPage renders all categories.
func (h *Handler) CategoriesPage(c fiber.Ctx) error {
	ctx := c.Context()
	categories, err := h.categories.ActiveWithCounts(ctx)
	if err != nil {
		return err
	}
	return h.renderStore(c, "storefront/categories", fiber.Map{
		"Title":      "Categorias — VESTRA",
		"MetaDesc":   "Descubra T-shirts, tênis e bonés da coleção VESTRA.",
		"Categories": categories,
	})
}

// ProductPage renders the product detail page.
func (h *Handler) ProductPage(c fiber.Ctx) error {
	ctx := c.Context()
	slug := c.Params("slug")

	product, err := h.products.GetBySlug(ctx, slug, true)
	if err != nil {
		return c.Status(404).SendString("Produto não encontrado")
	}

	related, err := h.products.Related(ctx, product, 4)
	if err != nil {
		return err
	}

	sizes := distinctSizes(product.Variants)
	colors := distinctColors(product.Variants)

	return h.renderStore(c, "storefront/product", fiber.Map{
		"Title":       product.Name + " — VESTRA",
		"MetaDesc":    truncateDesc(product.Description, 160),
		"Product":     product,
		"Sizes":       sizes,
		"Colors":      colors,
		"Related":     related,
		"FreeShipMin": h.cfg.FreeShipMin,
	})
}

// About renders the about page.
func (h *Handler) About(c fiber.Ctx) error {
	return h.renderStore(c, "storefront/about", fiber.Map{
		"Title":     "Sobre — VESTRA",
		"MetaDesc":  "Conheça a VESTRA, uma marca de moda masculina essencial.",
		"HeroImage": "https://images.unsplash.com/photo-1551028719-00167b16eac5?q=80&w=1800&auto=format&fit=crop",
	})
}

// Newsletter handles the newsletter subscription form.
func (h *Handler) Newsletter(c fiber.Ctx) error {
	email := strings.TrimSpace(c.FormValue("email"))
	if !validEmail(email) {
		return c.Redirect().With("error", "Informe um e-mail válido.").Back("/")
	}
	if err := h.newsletter.Subscribe(c.Context(), email); err != nil {
		return c.Redirect().With("error", "Não foi possível concluir a inscrição.").Back("/")
	}
	return c.Redirect().With("success", "Inscrição confirmada. Bem-vindo à VESTRA.").Back("/")
}

func distinctSizes(variants []models.ProductVariant) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range variants {
		if v.Size != "" && !seen[v.Size] {
			seen[v.Size] = true
			out = append(out, v.Size)
		}
	}
	return out
}

func distinctColors(variants []models.ProductVariant) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range variants {
		if v.Color != "" && !seen[v.Color] {
			seen[v.Color] = true
			out = append(out, v.Color)
		}
	}
	return out
}

func truncateDesc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
