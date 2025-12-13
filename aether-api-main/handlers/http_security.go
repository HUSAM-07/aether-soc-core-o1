package handlers

import (
	"net/http"
)

func HandleHttpSecurity() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, err := extractURL(r)
		if err != nil {
			JSONError(w, err, http.StatusBadRequest)
			return
		}

		// Stub response
		JSON(w, map[string]any{"message": "Not implemented"}, http.StatusOK)
	}
}
