package services

import (
	"context"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/claudiovictors/api/models"
	"github.com/claudiovictors/api/repositories"
)

// AuthService handles customer registration and authentication.
type AuthService struct {
	customers *repositories.CustomerRepo
}

func NewAuthService(customers *repositories.CustomerRepo) *AuthService {
	return &AuthService{customers: customers}
}

// Register creates a new customer account. Returns a validation error map.
func (s *AuthService) Register(ctx context.Context, name, email, phone, password string) (models.Customer, error, map[string]string) {
	errs := map[string]string{}

	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	phone = strings.TrimSpace(phone)

	if name == "" || len([]rune(name)) < 3 {
		errs["name"] = "Informe o seu nome completo."
	}
	if email == "" {
		errs["email"] = "Informe o seu e-mail."
	} else if !emailRe.MatchString(email) {
		errs["email"] = "Informe um e-mail válido."
	}
	if phone == "" {
		errs["phone"] = "Informe o seu telefone."
	}
	if len(password) < 8 {
		errs["password"] = "A senha deve ter pelo menos 8 caracteres."
	}
	if len(errs) > 0 {
		return models.Customer{}, nil, errs
	}

	exists, err := s.customers.EmailExists(ctx, email)
	if err != nil {
		return models.Customer{}, err, nil
	}
	if exists {
		errs["email"] = "Já existe uma conta com este e-mail."
		return models.Customer{}, nil, errs
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.Customer{}, err, nil
	}

	id, err := s.customers.Create(ctx, name, email, phone, string(hash))
	if err != nil {
		return models.Customer{}, err, nil
	}

	customer, err := s.customers.GetByID(ctx, id)
	if err != nil {
		return models.Customer{}, err, nil
	}
	return customer, nil, nil
}

// Login authenticates a customer by email and password.
func (s *AuthService) Login(ctx context.Context, email, password string) (models.Customer, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	customer, err := s.customers.GetByEmail(ctx, email)
	if err != nil {
		return models.Customer{}, errors.New("credenciais inválidas")
	}
	if bcrypt.CompareHashAndPassword([]byte(customer.Password), []byte(password)) != nil {
		return models.Customer{}, errors.New("credenciais inválidas")
	}
	return customer, nil
}
