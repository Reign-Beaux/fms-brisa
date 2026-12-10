package movementtypes

import (
	"context"
	"errors"
	"fms/internal/features/movementtypes/commands/createmovementtype"
	"fms/internal/features/movementtypes/commands/deletemovementtype"
	"fms/internal/features/movementtypes/commands/updatemovementtype"
	"fms/internal/features/movementtypes/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"testing"
)

type fake struct {
	old  domain.MovementType
	used bool
}

func (f *fake) List(context.Context, string) ([]domain.MovementType, error) { return nil, nil }
func (f *fake) Get(context.Context, uuid.UUID) (domain.MovementType, error) { return f.old, nil }
func (f *fake) Create(_ context.Context, m domain.MovementType) (domain.MovementType, error) {
	return m, nil
}
func (f *fake) Update(_ context.Context, m domain.MovementType) (domain.MovementType, error) {
	return m, nil
}
func (f *fake) Delete(context.Context, uuid.UUID) error               { return nil }
func (f *fake) HasMovements(context.Context, uuid.UUID) (bool, error) { return f.used, nil }
func TestHandlers(t *testing.T) {
	ctx := context.Background()
	f := &fake{}
	for _, tc := range []struct {
		m     domain.MovementType
		field string
	}{{domain.MovementType{}, "name"}, {domain.MovementType{Name: "x"}, "applies_to"}, {domain.MovementType{Name: "x", AppliesTo: "account"}, "direction"}} {
		_, err := createmovementtype.Handle(ctx, f, tc.m)
		var e *kernel.Error
		if !errors.As(err, &e) || e.Details["field"] != tc.field {
			t.Fatalf("%s: %v", tc.field, err)
		}
	}
	m := domain.MovementType{Name: "  x  ", AppliesTo: "account", Direction: "expense"}
	out, err := createmovementtype.Handle(ctx, f, m)
	if err != nil || out.Name != "x" {
		t.Fatal(out, err)
	}
	f.old = out
	f.old.IsCreditCardPayment = true
	id := uuid.NewString()
	if _, err = updatemovementtype.Handle(ctx, f, id, m); err != nil {
		t.Fatal(err)
	}
	m.Direction = "income"
	if _, err = updatemovementtype.Handle(ctx, f, id, m); err == nil {
		t.Fatal("payment change accepted")
	}
	if err = deletemovementtype.Handle(ctx, f, id); err == nil {
		t.Fatal("payment deletion accepted")
	}
	f.old.IsCreditCardPayment = false
	f.used = true
	if _, err = updatemovementtype.Handle(ctx, f, id, m); err == nil {
		t.Fatal("used type changed")
	}
}
