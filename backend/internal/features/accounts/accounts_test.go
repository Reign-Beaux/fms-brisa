package accounts_test

import (
	"context"
	"errors"
	"fms/internal/features/accounts/commands/createaccount"
	"fms/internal/features/accounts/commands/deleteaccount"
	"fms/internal/features/accounts/commands/updateaccount"
	"fms/internal/features/accounts/domain"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"testing"
)

type fake struct {
	value string
	err   error
}

func (f *fake) ListAccounts(context.Context) ([]domain.Account, error) { return nil, f.err }
func (f *fake) CreateAccount(_ context.Context, _, _ uuid.UUID, v string) (domain.Account, error) {
	f.value = v
	return domain.Account{}, f.err
}
func (f *fake) UpdateAccount(_ context.Context, _, _ uuid.UUID, v string) (domain.Account, error) {
	f.value = v
	return domain.Account{}, f.err
}
func (f *fake) DeleteAccount(context.Context, uuid.UUID) error { return f.err }
func TestHandlers(t *testing.T) {
	f := &fake{}
	ctx := kernel.WithActor(context.Background(), kernel.Actor{UserID: uuid.New()})
	bank := uuid.NewString()
	if _, e := createaccount.Handle(ctx, f, bank, "  ñ-123  "); e != nil || f.value != "ñ-123" {
		t.Fatalf("trim: %q %v", f.value, e)
	}
	for _, tc := range []struct{ bank, value, field string }{{"", "x", "bank_id"}, {"bad", "x", "bank_id"}, {bank, "  ", "account_number"}} {
		_, e := createaccount.Handle(ctx, f, tc.bank, tc.value)
		var ke *kernel.Error
		if !errors.As(e, &ke) || ke.Kind != kernel.InvalidKind || ke.Details["field"] != tc.field {
			t.Fatalf("validation: %v", e)
		}
	}
	if _, e := createaccount.Handle(context.Background(), f, bank, "x"); e == nil {
		t.Fatal("missing actor")
	}
	if _, e := updateaccount.Handle(ctx, f, "bad", bank, "x"); e == nil || e.(*kernel.Error).Kind != kernel.NotFoundKind {
		t.Fatal(e)
	}
	if e := deleteaccount.Handle(ctx, f, "bad"); e == nil || e.(*kernel.Error).Kind != kernel.NotFoundKind {
		t.Fatal(e)
	}
	sentinel := errors.New("repo")
	f.err = sentinel
	if _, e := createaccount.Handle(ctx, f, bank, "x"); !errors.Is(e, sentinel) {
		t.Fatal(e)
	}
}
