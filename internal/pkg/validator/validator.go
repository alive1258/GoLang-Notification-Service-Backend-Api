package validator

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

var v = validator.New()

func Struct(s any) error {
	return v.Struct(s)
}

func Email(s string) bool {
	s = strings.TrimSpace(s)
	return strings.Contains(s, "@") && strings.Contains(s, ".") && len(s) >= 5
}

func Phone(s string) bool {
	if len(s) < 8 {
		return false
	}
	for i, r := range s {
		if r == '+' && i == 0 {
			continue
		}
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func NonEmpty(s string) bool { return strings.TrimSpace(s) != "" }