package app

import (
	"context"
	"encoding/json"
	"fms/internal/kernel"
	"fms/internal/platform/rest"
	"github.com/google/uuid"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIntegration(t *testing.T) {
	a, err := New(context.Background(), devConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	s := httptest.NewServer(a.Handler())
	defer s.Close()
	for _, tc := range []struct{ path, want string }{{"/healthz", "ok"}, {"/readyz", "ready"}} {
		r, err := http.Get(s.URL + tc.path)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r.Body)
		r.Body.Close()
		if err != nil || r.StatusCode != 200 || !strings.Contains(string(b), tc.want) {
			t.Fatalf("%s: %d %s %v", tc.path, r.StatusCode, b, err)
		}
	}
}

func TestUsersAndSessionIntegration(t *testing.T) {
	cfg := devConfig(t)
	if cfg.Auth.CookieSecure {
		t.Fatal("development cookie must be insecure")
	}
	a, err := New(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.Mux().HandleFunc("GET /api/protected", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := kernel.ActorFrom(r.Context()); !ok {
			t.Error("missing actor")
		}
		w.WriteHeader(200)
	})
	request := func(method, path, body, cookie string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: rest.UserCookie, Value: cookie})
		}
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	w := request("GET", "/api/users", "", "")
	var list struct {
		Items []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Lastname string `json:"lastname"`
		} `json:"items"`
	}
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 2 || list.Items[0].Name != "Brenda Lizbeth" || list.Items[1].Name != "Saul Antonio" || list.Items[0].Lastname == "" {
		t.Fatalf("users: %+v", list.Items)
	}
	id := list.Items[0].ID
	w = request("POST", "/api/session", `{"user_id":"`+id+`"}`, "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	c := w.Result().Cookies()[0]
	if c.Value != id || c.Secure || !c.HttpOnly || c.Path != "/" || c.MaxAge != 31536000 || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie %+v", c)
	}
	var user struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &user); err != nil || user.ID != id {
		t.Fatalf("user %+v %v", user, err)
	}
	for _, tc := range []struct {
		method, path, body, cookie string
		status                     int
	}{{"GET", "/api/session", "", id, 200}, {"GET", "/api/session", "", "", 401}, {"GET", "/api/session", "", "bad", 401}, {"GET", "/api/session", "", uuid.NewString(), 401}, {"POST", "/api/session", `{"user_id":"` + uuid.NewString() + `"}`, "", 404}, {"POST", "/api/session", `{}`, "", 400}, {"POST", "/api/session", `{"user_id":"bad"}`, "", 400}, {"DELETE", "/api/session", "", "", 204}, {"GET", "/api/protected", "", "", 401}, {"GET", "/api/protected", "", id, 200}} {
		w = request(tc.method, tc.path, tc.body, tc.cookie)
		if w.Code != tc.status {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body)
		}
		if tc.method == "DELETE" && !strings.Contains(w.Header().Get("Set-Cookie"), "Max-Age=0") {
			t.Error(w.Header())
		}
	}
}
