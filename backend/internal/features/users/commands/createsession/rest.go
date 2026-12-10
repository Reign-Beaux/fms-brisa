package createsession

import (
	"encoding/json"
	"fms/internal/features/users/domain"
	"fms/internal/platform/rest"
	"io"
	"net/http"
)

func REST(repo domain.Repository, cookie func(string) *http.Cookie) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			UserID string `json:"user_id"`
		}
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&body); err != nil {
			rest.WriteError(w, Invalid())
			return
		}
		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			rest.WriteError(w, Invalid())
			return
		}
		u, err := Handle(r.Context(), repo, body.UserID)
		if err != nil {
			rest.WriteError(w, err)
			return
		}
		http.SetCookie(w, cookie(u.ID.String()))
		rest.WriteJSON(w, 200, u)
	}
}
