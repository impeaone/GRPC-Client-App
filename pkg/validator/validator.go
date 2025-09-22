package validator

import "strings"

func ValidateEmail(email string) bool {
	if strings.TrimSpace(email) == "" || len(email) < 8 || len(email) > 150 ||
		!strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return false
	}

	return true
}
