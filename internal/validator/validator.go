package validator

import (
	"net/url"
)

// IsValidURL checks if a provided string is a valid HTTP/HTTPS URL.
func IsValidURL(str string) bool {
	u, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}

	// Ensure the scheme is HTTP or HTTPS
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	// Ensure there is a host (e.g., to reject "http://")
	if u.Host == "" {
		return false
	}

	return true
}
