package handlers

import (
	"fmt"
	"io"
	"net/http"
)

func HandleSecurityTxt() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawURL, err := extractURL(r)
		if err != nil {
			JSONError(w, ErrMissingURLParameter, http.StatusBadRequest)
			return
		}

		// Construct security.txt URL
		scheme := rawURL.Scheme
		if scheme == "" {
			scheme = "http"
		}
		host := rawURL.Host
		securityURL := fmt.Sprintf("%s://%s/.well-known/security.txt", scheme, host)

		resp, err := http.Get(securityURL)
		if err != nil {
			JSONError(w, err, http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			JSONError(w, fmt.Errorf("security.txt not found (status: %d)", resp.StatusCode), http.StatusNotFound)
			return
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			JSONError(w, err, http.StatusInternalServerError)
			return
		}

		// Return result in a structure compatible with frontend
		result := map[string]interface{}{
			"found":   true,
			"content": string(body),
			"url":     securityURL,
		}

		JSON(w, result, http.StatusOK)
	})
}
