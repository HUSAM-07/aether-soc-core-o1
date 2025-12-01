package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func HandleWhois(apiKey string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if apiKey == "" {
			JSONError(w, fmt.Errorf("WhoAPI key not configured"), http.StatusServiceUnavailable)
			return
		}

		rawURL, err := extractURL(r)
		if err != nil {
			JSONError(w, ErrMissingURLParameter, http.StatusBadRequest)
			return
		}

		domain := rawURL.Hostname()
		apiURL := fmt.Sprintf("https://api.whoapi.com/?domain=%s&r=whois&apikey=%s", domain, apiKey)

		resp, err := http.Get(apiURL)
		if err != nil {
			JSONError(w, err, http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		var result interface{}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			JSONError(w, err, http.StatusInternalServerError)
			return
		}

		JSON(w, result, http.StatusOK)
	})
}
