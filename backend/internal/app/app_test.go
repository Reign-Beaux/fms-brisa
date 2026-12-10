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
	"strconv"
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

func TestCatalogIntegration(t *testing.T) {
	ctx := context.Background()
	a, err := New(ctx, devConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	var user uuid.UUID
	if err = a.pool.QueryRow(ctx, "SELECT id FROM users ORDER BY name LIMIT 1").Scan(&user); err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body string, auth bool) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if auth {
			r.AddCookie(&http.Cookie{Name: rest.UserCookie, Value: user.String()})
		}
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int, contains string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("want %d %q, got %d %s", status, contains, w.Code, w.Body.String())
		}
	}
	for _, tc := range []struct{ path, table, noun string }{{"banks", "banks", "banco"}, {"services", "services", "servicio"}} {
		t.Run(tc.path, func(t *testing.T) {
			prefix := "/api/" + tc.path
			name := "Test " + uuid.NewString()
			other := "Test " + uuid.NewString()
			w := request("GET", prefix, "", false)
			check(w, 401, "")
			w = request("POST", prefix, `{"name":"  `+name+`  "}`, true)
			check(w, 201, name)
			var one struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}
			if err = json.Unmarshal(w.Body.Bytes(), &one); err != nil || one.Name != name {
				t.Fatal(one, err)
			}
			defer func() {
				if _, err := a.pool.Exec(ctx, "DELETE FROM "+tc.table+" WHERE id=$1", one.ID); err != nil {
					t.Error(err)
				}
			}()
			w = request("GET", prefix, "", true)
			check(w, 200, name)
			var listed struct {
				Items []struct {
					Name string `json:"name"`
				} `json:"items"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &listed); err != nil {
				t.Fatal(err)
			}
			for i := 1; i < len(listed.Items); i++ {
				if listed.Items[i-1].Name > listed.Items[i].Name {
					t.Fatal("lista fuera de orden", listed.Items)
				}
			}
			var saved string
			if err := a.pool.QueryRow(ctx, "SELECT name FROM "+tc.table+" WHERE id=$1", one.ID).Scan(&saved); err != nil || saved != name {
				t.Fatal(saved, err)
			}
			for _, body := range []string{`{"name":""}`, `{"name":"  "}`, `{}`, `{"name":null}`, `{"name":5}`, `{} {}`} {
				check(request("POST", prefix, body, true), 400, "")
			}
			check(request("POST", prefix, `{"name":" `+name+` "}`, true), 409, "Ya existe un "+tc.noun+" con ese nombre")
			w = request("POST", prefix, `{"name":"`+other+`"}`, true)
			check(w, 201, other)
			var two struct {
				ID string `json:"id"`
			}
			if err = json.Unmarshal(w.Body.Bytes(), &two); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if _, err := a.pool.Exec(ctx, "DELETE FROM "+tc.table+" WHERE id=$1", two.ID); err != nil {
					t.Error(err)
				}
			}()
			check(request("PUT", prefix+"/"+one.ID, `{"name":"`+other+`"}`, true), 409, "")
			check(request("PUT", prefix+"/"+one.ID, `{"name":"  `+name+` editado  "}`, true), 200, name+" editado")
			for _, id := range []string{"bad", uuid.NewString()} {
				check(request("PUT", prefix+"/"+id, `{"name":"ok"}`, true), 404, "")
				check(request("DELETE", prefix+"/"+id, "", true), 404, "")
			}
			check(request("DELETE", prefix+"/"+two.ID, "", true), 204, "")
		})
	}
}

func TestCatalogReferencesAndMovementTypes(t *testing.T) {
	ctx := context.Background()
	a, err := New(ctx, devConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	var user uuid.UUID
	if err = a.pool.QueryRow(ctx, "SELECT id FROM users ORDER BY name LIMIT 1").Scan(&user); err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: rest.UserCookie, Value: user.String()})
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int, contains string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("want %d %q: %d %s", status, contains, w.Code, w.Body)
		}
	}
	bank, service, account, card, kind, am, cm := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := a.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	cleanup := func(sql string, args ...any) {
		t.Helper()
		if _, err := a.pool.Exec(ctx, sql, args...); err != nil {
			t.Error(err)
		}
	}
	exec("INSERT INTO banks(id,name) VALUES($1,$2)", bank, "Test "+bank.String())
	defer cleanup("DELETE FROM banks WHERE id=$1", bank)
	exec("INSERT INTO services(id,name) VALUES($1,$2)", service, "Test "+service.String())
	defer cleanup("DELETE FROM services WHERE id=$1", service)
	exec("INSERT INTO accounts(id,account_type,user_id,bank_id,account_number) VALUES($1,'bank',$2,$3,'test')", account, user, bank)
	defer cleanup("DELETE FROM accounts WHERE id=$1", account)
	check(request("DELETE", "/api/banks/"+bank.String(), ""), 409, "El banco está en uso")
	exec("INSERT INTO credit_cards(id,user_id,bank_id,name) VALUES($1,$2,$3,'test')", card, user, bank)
	defer cleanup("DELETE FROM credit_cards WHERE id=$1", card)
	exec("INSERT INTO movement_types(id,name,applies_to,direction) VALUES($1,$2,'account','expense')", kind, "Test "+kind.String())
	defer cleanup("DELETE FROM movement_types WHERE id=$1", kind)
	exec("INSERT INTO account_movements(id,account_id,amount,occurred_at,movement_type_id,service_id,created_by) VALUES($1,$2,1,CURRENT_DATE,$3,$4,$5)", am, account, kind, service, user)
	defer cleanup("DELETE FROM account_movements WHERE id=$1", am)
	check(request("DELETE", "/api/services/"+service.String(), ""), 409, "El servicio está en uso")
	check(request("PUT", "/api/movement-types/"+kind.String(), `{"name":"Cambio `+kind.String()+`","applies_to":"account","direction":"income"}`), 409, "El tipo ya tiene movimientos")
	check(request("PUT", "/api/movement-types/"+kind.String(), `{"name":"Cambio `+kind.String()+`","applies_to":"account","direction":"expense"}`), 200, "Cambio")
	check(request("DELETE", "/api/movement-types/"+kind.String(), ""), 409, "El tipo está en uso")
	exec("INSERT INTO credit_card_movements(id,credit_card_id,amount,occurred_at,movement_type_id,service_id,created_by) VALUES($1,$2,1,CURRENT_DATE,$3,$4,$5)", cm, card, kind, service, user)
	defer cleanup("DELETE FROM credit_card_movements WHERE id=$1", cm)
	exec("DELETE FROM account_movements WHERE id=$1", am)
	check(request("DELETE", "/api/services/"+service.String(), ""), 409, "El servicio está en uso")
	exec("DELETE FROM accounts WHERE id=$1", account)
	check(request("DELETE", "/api/banks/"+bank.String(), ""), 409, "El banco está en uso")
	w := request("GET", "/api/movement-types", "")
	check(w, 200, "is_credit_card_payment")
	var list struct {
		Items []struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			AppliesTo string `json:"applies_to"`
			Direction string `json:"direction"`
			Payment   bool   `json:"is_credit_card_payment"`
		} `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	payments := 0
	for _, m := range list.Items {
		if !m.Payment {
			continue
		}
		payments++
		body := `{"name":` + strconv.Quote(m.Name) + `,"applies_to":` + strconv.Quote(m.AppliesTo) + `,"direction":` + strconv.Quote(m.Direction) + `}`
		check(request("PUT", "/api/movement-types/"+m.ID, body), 200, m.Name)
		check(request("DELETE", "/api/movement-types/"+m.ID, ""), 409, "no se puede borrar")
		check(request("PUT", "/api/movement-types/"+m.ID, `{"name":"x","applies_to":"account","direction":"income"}`), 409, "solo permite cambiar el nombre")
	}
	if payments < 2 {
		t.Fatalf("expected two payment types: %d", payments)
	}
	w = request("GET", "/api/movement-types?applies_to=account", "")
	check(w, 200, "")
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	for _, m := range list.Items {
		if m.AppliesTo != "account" {
			t.Fatal(m)
		}
	}
	check(request("GET", "/api/movement-types?applies_to=x", ""), 400, "applies_to")
	for _, tc := range []struct{ body, field string }{{`{"name":"x"}`, "applies_to"}, {`{"name":"x","applies_to":"account"}`, "direction"}, {`{"name":"x","applies_to":1,"direction":"income"}`, "applies_to"}} {
		check(request("POST", "/api/movement-types", tc.body), 400, tc.field)
	}
	name := "Test " + uuid.NewString()
	body := `{"name":` + strconv.Quote(name) + `,"applies_to":"account","direction":"income"}`
	w = request("POST", "/api/movement-types", body)
	check(w, 201, `"is_credit_card_payment":false`)
	var made struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &made); err != nil {
		t.Fatal(err)
	}
	defer cleanup("DELETE FROM movement_types WHERE id=$1", made.ID)
	check(request("POST", "/api/movement-types", body), 409, "Ya existe un tipo de movimiento")
	check(request("DELETE", "/api/movement-types/"+made.ID, ""), 204, "")
	check(request("DELETE", "/api/movement-types/"+uuid.NewString(), ""), 404, "")
}
