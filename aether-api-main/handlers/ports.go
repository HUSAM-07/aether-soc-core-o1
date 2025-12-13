package handlers

import (
	"net/http"
)

func HandleGetPorts() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, err := extractURL(r)
		if err != nil {
			JSONError(w, err, http.StatusBadRequest)
			return
		}

		// Stub response
		response := map[string][]int{
			"openPorts":   {},
			"failedPorts": {},
		}
		JSON(w, response, http.StatusOK)
	}
}
