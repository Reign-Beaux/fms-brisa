package deletesession

import "net/http"

func REST(cookie func() *http.Cookie) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, cookie())
		w.WriteHeader(http.StatusNoContent)
	}
}
