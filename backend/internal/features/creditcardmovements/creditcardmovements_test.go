package creditcardmovements_test

import (
	"context"
	"errors"
	"fms/internal/features/creditcardmovements/commands/createmovement"
	"fms/internal/features/creditcardmovements/domain"
	"fms/internal/features/creditcardmovements/queries/listmovements"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"testing"
)

func field(t *testing.T, e error, want string) {
	t.Helper()
	var x *kernel.Error
	if !errors.As(e, &x) {
		t.Fatalf("expected error: %v", e)
	}
	if x.Details["field"] != want {
		t.Fatalf("field: %+v", x)
	}
}
func TestValidate(t *testing.T) {
	id := uuid.NewString()
	bad := "bad"
	spaces := "   "
	text := " á \"😀\" "
	base := createmovement.Body{Amount: "-0.01", OccurredAt: "2026-01-01", MovementTypeID: &id}
	for _, v := range []string{"0", "0.00", "-0", "1.234", "1e3", "abc", "1000000000000"} {
		b := base
		b.Amount = v
		_, e := createmovement.Validate(b)
		field(t, e, "amount")
	}
	for _, v := range []string{"999999999999.99", "-0.01"} {
		b := base
		b.Amount = v
		if _, e := createmovement.Validate(b); e != nil {
			t.Fatal(e)
		}
	}
	b := base
	b.OccurredAt = "2026-02-30"
	_, e := createmovement.Validate(b)
	field(t, e, "occurred_at")
	b = base
	b.MovementTypeID = nil
	_, e = createmovement.Validate(b)
	field(t, e, "movement_type_id")
	b.MovementTypeID = &bad
	_, e = createmovement.Validate(b)
	field(t, e, "movement_type_id")
	b = base
	b.ServiceID = &bad
	_, e = createmovement.Validate(b)
	field(t, e, "service_id")
	b = base
	b.Description = &spaces
	in, e := createmovement.Validate(b)
	if e != nil || in.Description != nil {
		t.Fatal(in, e)
	}
	b.Description = &text
	in, e = createmovement.Validate(b)
	if e != nil || in.Description == nil || *in.Description != "á \"😀\"" {
		t.Fatal(in, e)
	}
}
func TestRules(t *testing.T) {
	for _, v := range []struct {
		mt            domain.MovementType
		amount, field string
	}{{domain.MovementType{AppliesTo: "account"}, "1", "movement_type_id"}, {domain.MovementType{AppliesTo: "credit_card", Direction: "income"}, "-1", "amount"}, {domain.MovementType{AppliesTo: "credit_card", Direction: "expense"}, "1", "amount"}} {
		field(t, domain.CheckRules(v.mt, domain.Input{Amount: v.amount}), v.field)
	}
	if e := domain.CheckRules(domain.MovementType{AppliesTo: "credit_card", Direction: "income"}, domain.Input{Amount: "1"}); e != nil {
		t.Fatal(e)
	}
}
func TestListValidation(t *testing.T) {
	for _, month := range []string{"", "2026-13", "2026-1", "2026-01-15"} {
		_, _, _, e := listmovements.Handle(context.Background(), nil, uuid.NewString(), month)
		field(t, e, "month")
	}
	_, _, _, e := listmovements.Handle(context.Background(), nil, "bad", "2026-01")
	var ke *kernel.Error
	if !errors.As(e, &ke) || ke.Kind != kernel.NotFoundKind {
		t.Fatalf("expected 404: %v", e)
	}
}
