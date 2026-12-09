package rest

import (
	"errors"
	"fms/internal/kernel"
	"log/slog"
	"net/http"
)

func WriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal"
	message := "error interno"
	var details map[string]any
	var e *kernel.Error
	if errors.As(err, &e) && e != nil {
		switch e.Kind {
		case kernel.InvalidKind:
			status = 400
		case kernel.NotFoundKind:
			status = 404
		case kernel.ConflictKind:
			status = 409
		case kernel.ForbiddenKind:
			status = 403
		case kernel.UnauthorizedKind:
			status = 401
		}
		if status != 500 {
			code = string(e.Kind)
			message = e.Message
			details = e.Details
		}
	}
	if status == 500 {
		slog.Error("request failed", "error", err)
	}
	WriteJSON(w, status, map[string]any{"error": map[string]any{"code": code, "message": message, "details": details}})
}
