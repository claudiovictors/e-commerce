package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/claudiovictors/api/config"
)

// Payment methods.
const (
	PaymentCash = "cash" // pagamento na entrega
	PaymentMCX  = "mcx"  // Multicaixa Express
	PaymentWise = "wise" // transferência internacional (Wise)
)

// Payment statuses stored on the order.
const (
	PaymentPending = "Pendente"
	PaymentPaid    = "Pago"
	PaymentFailed  = "Falhado"
	PaymentCancel  = "Cancelado"
)

// PaymentMethod describes a selectable payment option in the checkout.
type PaymentMethod struct {
	Code        string
	Name        string
	Description string
	Badge       string
}

// PaymentRequest is what the checkout passes to the payment provider.
type PaymentRequest struct {
	OrderID       int64
	OrderNumber   string
	Amount        float64
	Currency      string
	CustomerName  string
	CustomerPhone string
	CustomerEmail string
}

// PaymentResult is the outcome of starting a payment.
type PaymentResult struct {
	// RedirectURL is where the customer should be sent next.
	// In sandbox mode this is an internal VESTRA page; in production it
	// is the payment provider page.
	RedirectURL string
	// Reference is the provider payment reference (when available).
	Reference string
	// Sandbox is true when the payment was simulated locally.
	Sandbox bool
}

// WiseAccount is the VESTRA bank data used for international transfers.
type WiseAccount struct {
	AccountName string
	IBAN        string
	BIC         string
	SortCode    string
	Reference   string
}

// PaymentService orchestrates the payment providers.
// By default it runs in sandbox mode so the whole checkout flow works
// without credentials. Configure MCX_* variables (and set PAYMENT_SANDBOX=false)
// to talk to the real Multicaixa Express API.
type PaymentService struct {
	cfg  *config.Config
	http *http.Client
}

func NewPaymentService(cfg *config.Config) *PaymentService {
	return &PaymentService{
		cfg:  cfg,
		http: &http.Client{Timeout: 15 * time.Second},
	}
}

// Sandbox reports whether payments are simulated locally.
func (s *PaymentService) Sandbox() bool {
	return s.cfg.PaymentSandbox
}

// Methods returns the enabled payment options for the checkout.
func (s *PaymentService) Methods() []PaymentMethod {
	var out []PaymentMethod
	if s.cfg.PayCashEnabled {
		out = append(out, PaymentMethod{
			Code:        PaymentCash,
			Name:        "Pagamento na entrega",
			Description: "Pague em dinheiro ou Multicaixa quando receber o pedido.",
		})
	}
	if s.cfg.PayMCXEnabled {
		badge := ""
		if s.Sandbox() && s.cfg.MCXBaseURL == "" {
			badge = "simulação"
		}
		out = append(out, PaymentMethod{
			Code:        PaymentMCX,
			Name:        "Multicaixa Express",
			Description: "Pague online com a app Multicaixa Express.",
			Badge:       badge,
		})
	}
	if s.cfg.PayWiseEnabled {
		out = append(out, PaymentMethod{
			Code:        PaymentWise,
			Name:        "Transferência internacional (Wise)",
			Description: "Transfira via Wise; mostramos os dados bancários e a referência do pedido.",
			Badge:       "IBAN",
		})
	}
	return out
}

// IsEnabled reports whether a payment method is available.
func (s *PaymentService) IsEnabled(method string) bool {
	switch method {
	case PaymentCash:
		return s.cfg.PayCashEnabled
	case PaymentMCX:
		return s.cfg.PayMCXEnabled
	case PaymentWise:
		return s.cfg.PayWiseEnabled
	}
	return false
}

// Start begins the payment flow for an order. It returns a redirect target
// for MCX (provider page or internal sandbox page) and nil for cash.
func (s *PaymentService) Start(ctx context.Context, method string, req PaymentRequest) (*PaymentResult, error) {
	switch method {
	case PaymentMCX:
		return s.startMCX(ctx, req)
	case PaymentWise, PaymentCash:
		// Wise and cash do not redirect to an external provider at checkout.
		return nil, nil
	}
	return nil, fmt.Errorf("método de pagamento inválido")
}

// startMCX creates a Multicaixa Express payment request.
//
// Real flow (production, PAYMENT_SANDBOX=false):
//  1. POST {MCX_TOKEN_URL or MCX_BASE_URL + "/oauth/token"} with client
//     credentials → access_token.
//  2. POST {MCX_PAYMENT_URL or MCX_BASE_URL + "/payments"} with the payment
//     details → { paymentUrl } where the customer is redirected.
//
// The exact request/response shapes depend on your MCX merchant agreement —
// adjust the structs below to match the provider documentation. Sandbox mode
// is used until the credentials and endpoints are provided.
func (s *PaymentService) startMCX(ctx context.Context, req PaymentRequest) (*PaymentResult, error) {
	if s.cfg.PaymentSandbox || s.cfg.MCXBaseURL == "" {
		return &PaymentResult{
			RedirectURL: "/checkout/pagar/" + req.OrderNumber,
			Reference:   req.OrderNumber,
			Sandbox:     true,
		}, nil
	}

	tokenURL := s.cfg.MCXTokenURL
	if tokenURL == "" {
		tokenURL = s.cfg.MCXBaseURL + "/oauth/token"
	}
	payURL := s.cfg.MCXPaymentURL
	if payURL == "" {
		payURL = s.cfg.MCXBaseURL + "/payments"
	}

	token, err := s.mcxToken(ctx, tokenURL)
	if err != nil {
		return nil, fmt.Errorf("mcx token: %w", err)
	}

	body, _ := json.Marshal(map[string]any{
		"amount":      req.Amount,
		"currency":    req.Currency,
		"reference":   req.OrderNumber,
		"description": "Pedido " + req.OrderNumber + " — VESTRA",
		"customer": map[string]any{
			"name":  req.CustomerName,
			"phone": req.CustomerPhone,
			"email": req.CustomerEmail,
		},
	})
	if s.cfg.MCXMerchantCode != "" {
		body, _ = json.Marshal(map[string]any{
			"merchant":    s.cfg.MCXMerchantCode,
			"amount":      req.Amount,
			"currency":    req.Currency,
			"reference":   req.OrderNumber,
			"description": "Pedido " + req.OrderNumber + " — VESTRA",
			"customer": map[string]any{
				"name":  req.CustomerName,
				"phone": req.CustomerPhone,
				"email": req.CustomerEmail,
			},
		})
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, payURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("mcx payment: status %d: %s", resp.StatusCode, string(b))
	}

	var out struct {
		PaymentURL string `json:"paymentUrl"`
		Redirect   string `json:"redirect_url"`
		Reference  string `json:"reference"`
		PaymentID  string `json:"paymentId"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&out); err != nil {
		return nil, err
	}

	ref := out.Reference
	if ref == "" {
		ref = out.PaymentID
	}
	if ref == "" {
		ref = req.OrderNumber
	}
	return &PaymentResult{
		RedirectURL: firstNonEmpty(out.PaymentURL, out.Redirect),
		Reference:   ref,
	}, nil
}

type mcxTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

func (s *PaymentService) mcxToken(ctx context.Context, tokenURL string) (string, error) {
	form := "grant_type=client_credentials"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, bytes.NewBufferString(form))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	httpReq.SetBasicAuth(s.cfg.MCXClientID, s.cfg.MCXClientSecret)

	resp, err := s.http.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, string(b))
	}
	var out mcxTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if out.AccessToken == "" {
		return "", errors.New("resposta sem access_token")
	}
	return out.AccessToken, nil
}

// WiseDetails returns the transfer instructions for a Wise payment.
func (s *PaymentService) WiseDetails(orderNumber string) WiseAccount {
	return WiseAccount{
		AccountName: s.cfg.WiseAccountName,
		IBAN:        s.cfg.WiseIBAN,
		BIC:         s.cfg.WiseBIC,
		SortCode:    s.cfg.WiseSortCode,
		Reference:   orderNumber,
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
