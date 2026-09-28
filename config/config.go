package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// Config holds all runtime configuration for the application.
type Config struct {
	AppPort         string
	AppEnv          string
	AppURL          string
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	DBSSLMode       string
	AppSecret       string
	Currency        string
	StoreName       string
	LowStockLimit   int
	ShippingPrice   float64
	FreeShipMin     float64
	PaymentSandbox  bool
	PayCashEnabled  bool
	PayMCXEnabled   bool
	PayWiseEnabled  bool
	MCXBaseURL      string
	MCXClientID     string
	MCXClientSecret string
	MCXMerchantCode string
	MCXTokenURL     string
	MCXPaymentURL   string
	WiseAccountName string
	WiseIBAN        string
	WiseBIC         string
	WiseSortCode    string
}

// Load reads environment variables, falling back to a local .env file
// and sane defaults so the app runs out of the box in development.
func Load() *Config {
	loadDotEnv()

	cfg := &Config{
		AppPort:         getenv("APP_PORT", "8080"),
		AppEnv:          getenv("APP_ENV", "development"),
		AppURL:          getenv("APP_URL", "http://localhost:8080"),
		DBHost:          getenv("DB_HOST", "localhost"),
		DBPort:          getenv("DB_PORT", "5432"),
		DBUser:          getenv("DB_USER", "vestra"),
		DBPassword:      getenv("DB_PASSWORD", ""),
		DBName:          getenv("DB_NAME", "vestra"),
		DBSSLMode:       getenv("DB_SSLMODE", "disable"),
		AppSecret:       getenv("APP_SECRET", "change-me-in-production"),
		Currency:        getenv("CURRENCY", "Kz"),
		StoreName:       getenv("STORE_NAME", "VESTRA"),
		LowStockLimit:   getenvInt("LOW_STOCK_THRESHOLD", 10),
		ShippingPrice:   getenvFloat("SHIPPING_PRICE", 1500),
		FreeShipMin:     getenvFloat("FREE_SHIPPING_MIN", 20000),
		PaymentSandbox:  getenv("PAYMENT_SANDBOX", "true") == "true",
		PayCashEnabled:  getenv("PAY_CASH_ENABLED", "true") == "true",
		PayMCXEnabled:   getenv("PAY_MCX_ENABLED", "true") == "true",
		PayWiseEnabled:  getenv("PAY_WISE_ENABLED", "true") == "true",
		MCXBaseURL:      getenv("MCX_BASE_URL", ""),
		MCXClientID:     getenv("MCX_CLIENT_ID", ""),
		MCXClientSecret: getenv("MCX_CLIENT_SECRET", ""),
		MCXMerchantCode: getenv("MCX_MERCHANT_CODE", ""),
		MCXTokenURL:     getenv("MCX_TOKEN_URL", ""),
		MCXPaymentURL:   getenv("MCX_PAYMENT_URL", ""),
		WiseAccountName: getenv("WISE_ACCOUNT_NAME", "VESTRA, LDA"),
		WiseIBAN:        getenv("WISE_IBAN", "BE71 9670 6474 6155"),
		WiseBIC:         getenv("WISE_BIC", "TRWIBEB1XXX"),
		WiseSortCode:    getenv("WISE_SORT_CODE", ""),
	}
	return cfg
}

// DSN returns the PostgreSQL connection string.
func (c *Config) DSN() string {
	return "host=" + c.DBHost +
		" port=" + c.DBPort +
		" user=" + c.DBUser +
		" password=" + c.DBPassword +
		" dbname=" + c.DBName +
		" sslmode=" + c.DBSSLMode
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getenvFloat(key string, fallback float64) float64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			return n
		}
	}
	return fallback
}

// loadDotEnv reads a KEY=VALUE .env file into the process environment
// without overriding variables that are already set.
func loadDotEnv() {
	f, err := os.Open(".env")
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k == "" || os.Getenv(k) != "" {
			continue
		}
		_ = os.Setenv(k, v)
	}
}
