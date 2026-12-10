package creditcards_test

import (
	"context"
	"errors"
	"fms/internal/features/creditcards/commands/createcreditcard"
	"fms/internal/features/creditcards/commands/deletecreditcard"
	"fms/internal/features/creditcards/commands/updatecreditcard"
	"fms/internal/features/creditcards/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"testing"
)

type fake struct {
	value string
	err   error
}

func (f *fake) ListCreditCards(context.Context) ([]domain.CreditCard, error) { return nil, f.err }
func (f *fake) CreateCreditCard(_ context.Context, _, _ uuid.UUID, v string) (domain.CreditCard, error) {
	f.value = v
	return domain.CreditCard{}, f.err
}
func (f *fake) UpdateCreditCard(_ context.Context, _, _ uuid.UUID, v string) (domain.CreditCard, error) {
	f.value = v
	return domain.CreditCard{}, f.err
}
func (f *fake) DeleteCreditCard(context.Context, uuid.UUID) error { return f.err }
func TestHandlers(t *testing.T) {
	f := &fake{}
	ctx := kernel.WithActor(context.Background(), kernel.Actor{UserID: uuid.New()})
	bank := uuid.NewString()
	if _, e := createcreditcard.Handle(ctx, f, bank, "  ñ-123  "); e != nil || f.value != "ñ-123" {
		t.Fatalf("trim: %q %v", f.value, e)
	}
	for _, tc := range []struct{ bank, value, field string }{{"", "x", "bank_id"}, {"bad", "x", "bank_id"}, {bank, "  ", "name"}} {
		_, e := createcreditcard.Handle(ctx, f, tc.bank, tc.value)
		var ke *kernel.Error
		if !errors.As(e, &ke) || ke.Kind != kernel.InvalidKind || ke.Details["field"] != tc.field {
			t.Fatalf("validation: %v", e)
		}
	}
	if _, e := createcreditcard.Handle(context.Background(), f, bank, "x"); e == nil {
		t.Fatal("missing actor")
	}
	if _, e := updatecreditcard.Handle(ctx, f, "bad", bank, "x"); e == nil || e.(*kernel.Error).Kind != kernel.NotFoundKind {
		t.Fatal(e)
	}
	if e := deletecreditcard.Handle(ctx, f, "bad"); e == nil || e.(*kernel.Error).Kind != kernel.NotFoundKind {
		t.Fatal(e)
	}
	sentinel := errors.New("repo")
	f.err = sentinel
	if _, e := createcreditcard.Handle(ctx, f, bank, "x"); !errors.Is(e, sentinel) {
		t.Fatal(e)
	}
}
