package createservice

import (
	"encoding/json"
	"errors"
	"fms/internal/features/services/domain"
	"fms/internal/kernel"
	"fms/internal/platform/rest"
	"io"
	"net/http"
)

func Decode(r *http.Request) (string, error) {
	var b struct {
		Name string `json:"name"`
	}
	d := json.NewDecoder(r.Body)
	if err := d.Decode(&b); err != nil {
		var t *json.UnmarshalTypeError
		if errors.As(err, &t) && t.Field != "" {
			return "", kernel.Invalid("Cuerpo inválido", map[string]any{"field": t.Field})
		}
		return "", kernel.Invalid("Cuerpo inválido", nil)
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return "", kernel.Invalid("Cuerpo inválido", nil)
	}
	return b.Name, nil
}
func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name, err := Decode(r)
		if err == nil {
			var b domain.Service
			b, err = Handle(r.Context(), repo, name)
			if err == nil {
				rest.WriteJSON(w, 201, b)
				return
			}
		}
		rest.WriteError(w, err)
	}
}
