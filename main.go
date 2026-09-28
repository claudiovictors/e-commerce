package main

import (
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/template/html/v3"

	"github.com/claudiovictors/api/config"
	"github.com/claudiovictors/api/database"
	"github.com/claudiovictors/api/handlers"
	"github.com/claudiovictors/api/repositories"
	"github.com/claudiovictors/api/routes"
	"github.com/claudiovictors/api/services"
	"github.com/claudiovictors/api/utils"
)

func main() {
	cfg := config.Load()

	engine := html.New("./templates", ".html")
	engine.Reload(false)
	registerTemplateFuncs(engine, cfg)

	app := fiber.New(fiber.Config{
		AppName:      "VESTRA",
		Views:        engine,
		ViewsLayout:  "",
		ErrorHandler: errorHandler,
	})

	app.Use(logger.New())
	app.Use(compress.New(compress.Config{Level: compress.LevelBestSpeed}))

	// Sessions (in-memory storage — replace with a shared store for multi-instance).
	sessHandler, _ := session.NewWithStore(session.Config{
		IdleTimeout:    24 * time.Hour,
		CookieHTTPOnly: true,
	})
	app.Use(sessHandler)

	// Database
	pool, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("falha ao ligar ao banco: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(pool); err != nil {
		log.Fatalf("falha ao migrar o banco: %v", err)
	}
	if err := database.Seed(pool); err != nil {
		log.Fatalf("falha ao popular o banco: %v", err)
	}

	// Dependencies
	categoryRepo := repositories.NewCategoryRepo(pool)
	productRepo := repositories.NewProductRepo(pool)
	orderRepo := repositories.NewOrderRepo(pool)
	adminRepo := repositories.NewAdminRepo(pool)
	customerRepo := repositories.NewCustomerRepo(pool)
	newsletterRepo := repositories.NewNewsletterRepo(pool)

	cartSvc := services.NewCartService(productRepo)
	checkoutSvc := services.NewCheckoutService(orderRepo, productRepo, cartSvc, cfg)
	authSvc := services.NewAuthService(customerRepo)
	paymentSvc := services.NewPaymentService(cfg)

	handler := handlers.New(cfg, categoryRepo, productRepo, orderRepo, adminRepo, customerRepo, newsletterRepo, cartSvc, checkoutSvc, authSvc, paymentSvc)

	routes.Register(app, handler)

	addr := ":" + cfg.AppPort
	log.Printf("VESTRA a correr em %s", cfg.AppURL)
	log.Printf("Dashboard em %s/admin", cfg.AppURL)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("erro ao iniciar o servidor: %v", err)
	}
}

func registerTemplateFuncs(engine *html.Engine, cfg *config.Config) {
	engine.AddFunc("money", func(v float64) string {
		return utils.FormatMoney(v, cfg.Currency)
	})
	engine.AddFunc("moneyCompact", func(v float64) string {
		return utils.FormatMoneyCompact(v, cfg.Currency)
	})
	engine.AddFunc("intComma", func(v int64) string {
		return utils.FormatInt(v)
	})
	engine.AddFunc("intCommaI", func(v int) string {
		return utils.FormatInt(int64(v))
	})
	engine.AddFunc("date", func(t time.Time) string {
		return utils.FormatDate(t)
	})
	engine.AddFunc("dateFormat", func(t time.Time) string {
		return utils.FormatDate(t)
	})
	engine.AddFunc("dateTime", func(t time.Time) string {
		return utils.FormatDateTime(t)
	})
	engine.AddFunc("add", func(a, b int) int {
		return a + b
	})
	engine.AddFunc("sub", func(a, b int) int {
		return a - b
	})
	engine.AddFunc("mul", func(a, b int) int {
		return a * b
	})
	engine.AddFunc("subf", func(a, b float64) float64 {
		return a - b
	})
	engine.AddFunc("mulf", func(a, b any) float64 {
		return toFloat(a) * toFloat(b)
	})
	engine.AddFunc("float", func(v int) float64 {
		return float64(v)
	})
	engine.AddFunc("lower", func(s string) string {
		return strings.ToLower(s)
	})
	engine.AddFunc("derefI64", func(v *int64) int64 {
		if v == nil {
			return 0
		}
		return *v
	})

	engine.AddFunc("discount", func(price, compare float64) int {
		if compare > price && compare > 0 {
			return int((compare - price) / compare * 100)
		}
		return 0
	})
	engine.AddFunc("pct", func(a, b float64) float64 {
		if b <= 0 {
			return 0
		}
		return a / b * 100
	})
	engine.AddFunc("contains", func(list []string, item string) bool {
		for _, s := range list {
			if s == item {
				return true
			}
		}
		return false
	})
	engine.AddFunc("selected", func(current, value string) bool {
		return current == value
	})
	engine.AddFunc("payName", func(code string) string {
		switch code {
		case "mcx":
			return "Multicaixa Express"
		case "wise":
			return "Transferência internacional (Wise)"
		case "cash":
			return "Pagamento na entrega"
		}
		if code == "" {
			return "—"
		}
		return code
	})
}

// toFloat coerces numeric template values to float64.
func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int32:
		return float64(n)
	case int64:
		return float64(n)
	case uint:
		return float64(n)
	case uint32:
		return float64(n)
	case uint64:
		return float64(n)
	}
	return 0
}

// errorHandler renders a friendly error page for unexpected failures.
func errorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	if code == fiber.StatusNotFound {
		return c.Status(404).SendString("Página não encontrada")
	}
	log.Printf("erro: %v", err)
	return c.Status(code).SendString("Ocorreu um erro inesperado. Tente novamente.")
}
