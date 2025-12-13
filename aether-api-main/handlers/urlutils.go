package handlers

import (
	"net/http"
	"net/url"
	"strings"
)


func extractURL(r *http.Request) (*url.URL, error) {
	rawURL := r.URL.Query().Get("url")
	if rawURL == "" {
		return nil, ErrMissingURLParameter
	}

	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "http://" + rawURL
	}

	return url.Parse(rawURL)
}
