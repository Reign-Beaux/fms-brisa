package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type ping struct {
	err   error
	calls int
}

func (p *ping) Ping(context.Context) (int32, error) { p.calls++; return 1, p.err }
func TestHealth(t *testing.T) {
	p := &ping{}
	m := http.NewServeMux()
	New(p).Register(m)
	for _, tc := range []struct {
		path, want string
		status     int
		err        error
	}{{"/healthz", "ok", 200, nil}, {"/readyz", "ready", 200, nil}, {"/readyz", "not_ready", 503, errors.New("down")}, {"/healthz", "ok", 200, errors.New("down")}} {
		p.err = tc.err
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
			t.Fatalf("%s %d %s", tc.path, w.Code, w.Body.String())
		}
	}
	if p.calls != 2 {
		t.Fatal(p.calls)
	}
}
