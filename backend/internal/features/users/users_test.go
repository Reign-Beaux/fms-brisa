package users

import (
	"context"
	"errors"
	"fms/internal/features/users/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeRepo struct {
	user  domain.User
	err   error
	empty bool
}

func (f fakeRepo) ListUsers(context.Context) ([]domain.User, error) {
	if f.empty {
		return nil, f.err
	}
	return []domain.User{f.user}, f.err
}
func (f fakeRepo) GetUser(_ context.Context, id uuid.UUID) (domain.User, error) {
	if f.err != nil {
		return domain.User{}, f.err
	}
	if id != f.user.ID {
		return domain.User{}, kernel.NotFound("Usuario no encontrado")
	}
	return f.user, nil
}
func TestHandlers(t *testing.T) {
	id := uuid.New()
	repo := fakeRepo{user: domain.User{ID: id, Name: "José", Lastname: "Peña"}}
	mux := http.NewServeMux()
	New(repo, true).Register(mux)
	for _, tc := range []struct {
		method, path, body, cookie string
		status                     int
	}{
		{"GET", "/api/users", "", "", 200}, {"POST", "/api/session", `{}`, "", 400}, {"POST", "/api/session", `{"user_id":123}`, "", 400}, {"POST", "/api/session", `{`, "", 400}, {"POST", "/api/session", `{"user_id":"abc"}`, "", 400}, {"POST", "/api/session", `{"user_id":"` + uuid.NewString() + `"}`, "", 404}, {"POST", "/api/session", `{"user_id":"` + strings.ToUpper(id.String()) + `"}`, "", 200}, {"GET", "/api/session", "", "", 401}, {"GET", "/api/session", "", "bad", 401}, {"GET", "/api/session", "", uuid.NewString(), 401}, {"GET", "/api/session", "", id.String(), 200}, {"DELETE", "/api/session", "", "", 204},
	} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.cookie != "" {
			r.AddCookie(&http.Cookie{Name: "fms_user", Value: tc.cookie})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Errorf("%s %s: %d %s", tc.method, tc.body, w.Code, w.Body.String())
		}
		if tc.method == "POST" && tc.status == 200 {
			c := w.Result().Cookies()[0]
			if c.Value != id.String() || !c.Secure || !c.HttpOnly || c.MaxAge != 31536000 || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
				t.Errorf("cookie: %+v", c)
			}
		}
		if tc.method == "DELETE" && !strings.Contains(w.Header().Get("Set-Cookie"), "Max-Age=0") {
			t.Error(w.Header())
		}
	}
	empty := http.NewServeMux()
	New(fakeRepo{empty: true}, false).Register(empty)
	w := httptest.NewRecorder()
	empty.ServeHTTP(w, httptest.NewRequest("GET", "/api/users", nil))
	if strings.TrimSpace(w.Body.String()) != `{"items":[]}` {
		t.Fatal(w.Body.String())
	}
	broken := http.NewServeMux()
	New(fakeRepo{err: errors.New("db")}, false).Register(broken)
	for _, path := range []string{"/api/users", "/api/session"} {
		r := httptest.NewRequest("GET", path, nil)
		r.AddCookie(&http.Cookie{Name: "fms_user", Value: id.String()})
		w := httptest.NewRecorder()
		broken.ServeHTTP(w, r)
		if w.Code != 500 {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
}
