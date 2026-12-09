package rest

import (
	"encoding/json"
	"errors"
	"fms/internal/kernel"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{{kernel.Invalid("bad", nil), 400, "invalid"}, {kernel.NotFound("bad"), 404, "not_found"}, {kernel.Conflict("bad", nil), 409, "conflict"}, {kernel.Forbidden("bad"), 403, "forbidden"}, {kernel.Unauthorized("bad"), 401, "unauthorized"}, {fmt.Errorf("wrap: %w", kernel.NotFound("bad")), 404, "not_found"}, {errors.New("secret"), 500, "internal"}, {nil, 500, "internal"}} {
		w := httptest.NewRecorder()
		WriteError(w, tc.err)
		var body struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
				Details any    `json:"details"`
			} `json:"error"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if w.Code != tc.status || body.Error.Code != tc.code || body.Error.Details != nil || strings.Contains(w.Body.String(), "secret") {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
	}
}
func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	WriteJSON(w, 201, map[string]string{"ok": "yes"})
	if w.Code != 201 || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatal(w)
	}
}
