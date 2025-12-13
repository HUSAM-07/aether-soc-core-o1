package handlers

import (
	"net/http"

	"github.com/xray-web/web-check-api/checks"
)

func HandleGetSocialTags(c *checks.SocialTags) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := extractURL(r)
		if err != nil {
			JSONError(w, err, http.StatusBadRequest)
			return
		}

		tags, err := c.GetSocialTags(r.Context(), u.String())
		if err != nil {
			JSONError(w, err, http.StatusInternalServerError)
			return
		}

		JSON(w, tags, http.StatusOK)
	}
}
