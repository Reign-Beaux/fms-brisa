package banks

import (
	"context"
	"errors"
	"fms/internal/features/banks/commands/createbank"
	"fms/internal/features/banks/commands/deletebank"
	"fms/internal/features/banks/commands/updatebank"
	"fms/internal/features/banks/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"testing"
)

type fake struct {
	name string
	err  error
}

func (f *fake) ListBanks(context.Context) ([]domain.Bank, error) { return nil, f.err }
func (f *fake) CreateBank(_ context.Context, n string) (domain.Bank, error) {
	f.name = n
	return domain.Bank{Name: n}, f.err
}
func (f *fake) UpdateBank(_ context.Context, _ uuid.UUID, n string) (domain.Bank, error) {
	f.name = n
	return domain.Bank{Name: n}, f.err
}
func (f *fake) DeleteBank(context.Context, uuid.UUID) error { return f.err }
func TestHandlers(t *testing.T) {
	ctx := context.Background()
	f := &fake{}
	b, err := createbank.Handle(ctx, f, "  Banco ñ  ")
	if err != nil || b.Name != "Banco ñ" {
		t.Fatal(b, err)
	}
	_, err = createbank.Handle(ctx, f, "   ")
	var e *kernel.Error
	if !errors.As(err, &e) || e.Details["field"] != "name" {
		t.Fatal(err)
	}
	_, err = updatebank.Handle(ctx, f, "bad", "ok")
	if !errors.As(err, &e) || e.Kind != kernel.NotFoundKind {
		t.Fatal(err)
	}
	want := kernel.Conflict("duplicado", nil)
	f.err = want
	_, err = createbank.Handle(ctx, f, "ok")
	if err != want {
		t.Fatal(err)
	}
	if err = deletebank.Handle(ctx, f, uuid.NewString()); err != want {
		t.Fatal(err)
	}
}
