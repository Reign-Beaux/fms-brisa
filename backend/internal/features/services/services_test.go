package services

import (
	"context"
	"errors"
	"fms/internal/features/services/commands/createservice"
	"fms/internal/features/services/commands/deleteservice"
	"fms/internal/features/services/commands/updateservice"
	"fms/internal/features/services/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"testing"
)

type fake struct {
	name string
	err  error
}

func (f *fake) ListServices(context.Context) ([]domain.Service, error) { return nil, f.err }
func (f *fake) CreateService(_ context.Context, n string) (domain.Service, error) {
	f.name = n
	return domain.Service{Name: n}, f.err
}
func (f *fake) UpdateService(_ context.Context, _ uuid.UUID, n string) (domain.Service, error) {
	f.name = n
	return domain.Service{Name: n}, f.err
}
func (f *fake) DeleteService(context.Context, uuid.UUID) error { return f.err }
func TestHandlers(t *testing.T) {
	ctx := context.Background()
	f := &fake{}
	b, err := createservice.Handle(ctx, f, "  Servicio ñ  ")
	if err != nil || b.Name != "Servicio ñ" {
		t.Fatal(b, err)
	}
	_, err = createservice.Handle(ctx, f, "   ")
	var e *kernel.Error
	if !errors.As(err, &e) || e.Details["field"] != "name" {
		t.Fatal(err)
	}
	_, err = updateservice.Handle(ctx, f, "bad", "ok")
	if !errors.As(err, &e) || e.Kind != kernel.NotFoundKind {
		t.Fatal(err)
	}
	want := kernel.Conflict("duplicado", nil)
	f.err = want
	_, err = createservice.Handle(ctx, f, "ok")
	if err != want {
		t.Fatal(err)
	}
	if err = deleteservice.Handle(ctx, f, uuid.NewString()); err != want {
		t.Fatal(err)
	}
}
