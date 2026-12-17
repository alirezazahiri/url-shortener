package validation

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ValidateURL checks that rawURL is an absolute HTTP/HTTPS URL with a valid host.
func ValidateURL(rawURL string) error {
	if strings.TrimSpace(rawURL) == "" {
		return errors.New("url is empty")
	}

	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("invalid url syntax: %w", err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("unsupported scheme %q: must be http or https", u.Scheme)
	}

	host := u.Hostname()
	if host == "" {
		return errors.New("missing host")
	}

	if !strings.Contains(host, ".") {
		return fmt.Errorf("invalid domain %q: missing TLD", host)
	}

	return nil
}
