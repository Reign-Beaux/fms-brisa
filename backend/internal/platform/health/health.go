package health

import (
	"context"
	"fms/internal/platform/rest"
	"log/slog"
	"net/http"
	"time"
)

type Pinger interface {
	Ping(context.Context) (int32, error)
}
type Health struct{ p Pinger }

func New(p Pinger) *Health         { return &Health{p: p} }
func (h *Health) Routes() []string { return []string{"GET /healthz", "GET /readyz"} }
func (h *Health) Register(m *http.ServeMux) {
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		rest.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	m.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if _, err := h.p.Ping(ctx); err != nil {
			slog.Error("readiness ping", "error", err)
			rest.WriteJSON(w, 503, map[string]string{"status": "not_ready"})
			return
		}
		rest.WriteJSON(w, 200, map[string]string{"status": "ready"})
	})
}
