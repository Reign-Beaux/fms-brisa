package rest

import (
	"context"
	"errors"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type resolver struct {
	exists bool
	err    error
}

func (r resolver) UserExists(context.Context, uuid.UUID) (bool, error) { return r.exists, r.err }
func TestCurrentUser(t *testing.T) {
	id := uuid.New()
	public := map[string]bool{"GET /api/users": true, "GET /api/session": true, "POST /api/session": true, "DELETE /api/session": true}
	for _, tc := range []struct {
		name, method, path, cookie string
		res                        resolver
		status                     int
		actor                      bool
	}{
		{"missing", "GET", "/api/private", "", resolver{}, 401, false}, {"bad", "GET", "/api/private", "bad", resolver{}, 401, false}, {"unknown", "GET", "/api/private", id.String(), resolver{}, 401, false}, {"valid", "GET", "/api/private", id.String(), resolver{exists: true}, 200, true}, {"error", "GET", "/api/private", id.String(), resolver{err: errors.New("db")}, 500, false}, {"users", "GET", "/api/users", "", resolver{}, 200, false}, {"get session", "GET", "/api/session", "", resolver{}, 200, false}, {"post session", "POST", "/api/session", "", resolver{}, 200, false}, {"delete session", "DELETE", "/api/session", "", resolver{}, 200, false}, {"put session", "PUT", "/api/session", "", resolver{}, 401, false}, {"health", "GET", "/healthz", "", resolver{}, 200, false}, {"ready", "GET", "/readyz", "", resolver{}, 200, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := CurrentUser(tc.res, public)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				a, ok := kernel.ActorFrom(r.Context())
				if ok != tc.actor || (ok && a.UserID != id) {
					t.Errorf("actor=%v %v", a, ok)
				}
				w.WriteHeader(200)
			}))
			r := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.cookie != "" {
				r.AddCookie(&http.Cookie{Name: UserCookie, Value: tc.cookie})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status %d: %s", w.Code, w.Body.String())
			}
			if tc.status == 401 && strings.TrimSpace(w.Body.String()) != `{"error":{"code":"unauthorized","details":null,"message":"Selecciona un usuario"}}` {
				t.Fatal(w.Body.String())
			}
		})
	}
}
