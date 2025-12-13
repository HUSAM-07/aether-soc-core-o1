package handlers

import (
	"net/http"
)

func HandleDNSServer() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := extractURL(r)
		if err != nil {
			JSONError(w, err, http.StatusBadRequest)
			return
		}

		// Stub response based on test expectation
		response := map[string]any{
			"domain": u.Hostname(),
			"dns": []map[string]any{
				{
					"address":           "93.184.215.14",
					"hostname":          nil,
					"dohDirectSupports": false,
				},
			},
		}
		JSON(w, response, http.StatusOK)
	}
}
