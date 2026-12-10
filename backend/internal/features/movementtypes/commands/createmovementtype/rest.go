package createmovementtype

import (
	"encoding/json"
	"errors"
	"fms/internal/features/movementtypes/domain"
	"fms/internal/kernel"
	"fms/internal/platform/rest"
	"io"
	"net/http"
)

func Decode(r *http.Request) (domain.MovementType, error) {
	var b struct {
		Name      string `json:"name"`
		AppliesTo string `json:"applies_to"`
		Direction string `json:"direction"`
	}
	d := json.NewDecoder(r.Body)
	if err := d.Decode(&b); err != nil {
		var t *json.UnmarshalTypeError
		if errors.As(err, &t) && t.Field != "" {
			return domain.MovementType{}, kernel.Invalid("Cuerpo inválido", map[string]any{"field": t.Field})
		}
		return domain.MovementType{}, kernel.Invalid("Cuerpo inválido", nil)
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return domain.MovementType{}, kernel.Invalid("Cuerpo inválido", nil)
	}
	return domain.MovementType{Name: b.Name, AppliesTo: b.AppliesTo, Direction: b.Direction}, nil
}
func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m, err := Decode(r)
		if err == nil {
			m, err = Handle(r.Context(), repo, m)
			if err == nil {
				rest.WriteJSON(w, 201, m)
				return
			}
		}
		rest.WriteError(w, err)
	}
}
