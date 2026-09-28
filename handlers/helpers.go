package handlers

import (
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v3"
)

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func validEmail(s string) bool {
	return emailPattern.MatchString(s)
}

// isAjax reports whether the request expects a JSON response.
func isAjax(c fiber.Ctx) bool {
	return c.Get("X-Requested-With") == "XMLHttpRequest" ||
		strings.Contains(c.Get("Accept"), "application/json")
}

func redirectBack(c fiber.Ctx, fallback string) error {
	return c.Redirect().Back(fallback)
}
