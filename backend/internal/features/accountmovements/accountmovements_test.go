package accountmovements_test

import (
	"context"
	"errors"
	"fms/internal/features/accountmovements/commands/createmovement"
	"fms/internal/features/accountmovements/domain"
	"fms/internal/features/accountmovements/queries/listmovements"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"net/http/httptest"
	"strings"
	"testing"
)

func field(t *testing.T, e error, want string) {
	t.Helper()
	var k *kernel.Error
	if !errors.As(e, &k) || k.Kind != kernel.InvalidKind || k.Details["field"] != want {
		t.Fatalf("want %s: %v", want, e)
	}
}
func TestValidate(t *testing.T) {
	for _, v := range []string{"0", "0.00", "-0", "1.234", "abc", "", "1e3", "1234567890123"} {
		_, e := createmovement.Validate(createmovement.Body{Amount: v, OccurredAt: "2026-01-01"})
		field(t, e, "amount")
	}
	for _, v := range []string{"-0.01", "999999999999.99"} {
		if _, e := createmovement.Validate(createmovement.Body{Amount: v, OccurredAt: "2026-01-01"}); e != nil {
			t.Fatal(e)
		}
	}
	for _, v := range []string{"2026-02-30", "2026-1-5", ""} {
		_, e := createmovement.Validate(createmovement.Body{Amount: "1", OccurredAt: v})
		field(t, e, "occurred_at")
	}
	bad := "bad"
	in, e := createmovement.Validate(createmovement.Body{Amount: "1", OccurredAt: "2026-01-01", CreditCardID: &bad})
	if e != nil {
		t.Fatal(e)
	}
	field(t, domain.CheckRules("bank", &domain.MovementType{AppliesTo: "account", Direction: "income"}, in), "credit_card_id")
	_, e = createmovement.Decode(httptest.NewRequest("POST", "/", strings.NewReader(`{"amount":1}`)))
	field(t, e, "amount")
	_, e = createmovement.Decode(httptest.NewRequest("POST", "/", strings.NewReader(`{} {}`)))
	if e == nil {
		t.Fatal("extra JSON accepted")
	}
}
func TestRules(t *testing.T) {
	id := uuid.New()
	desc := "ok"
	income := &domain.MovementType{AppliesTo: "account", Direction: "income"}
	expense := &domain.MovementType{AppliesTo: "account", Direction: "expense"}
	payment := &domain.MovementType{AppliesTo: "account", Direction: "expense", IsCreditCardPayment: true}
	for _, tc := range []struct {
		account string
		mt      *domain.MovementType
		in      domain.Input
		field   string
	}{{"bank", nil, domain.Input{Amount: "1"}, "movement_type_id"}, {"bank", &domain.MovementType{AppliesTo: "credit_card"}, domain.Input{Amount: "1"}, "movement_type_id"}, {"bank", income, domain.Input{Amount: "-1"}, "amount"}, {"bank", expense, domain.Input{Amount: "1"}, "amount"}, {"bank", payment, domain.Input{Amount: "-1"}, "credit_card_id"}, {"bank", income, domain.Input{Amount: "1", CreditCardID: &id}, "credit_card_id"}, {"cash", nil, domain.Input{MovementTypeID: &id}, "movement_type_id"}, {"cash", nil, domain.Input{CreditCardID: &id}, "credit_card_id"}, {"cash", nil, domain.Input{ServiceID: &id}, "service_id"}, {"cash", nil, domain.Input{}, "description"}} {
		field(t, domain.CheckRules(tc.account, tc.mt, tc.in), tc.field)
	}
	if e := domain.CheckRules("cash", nil, domain.Input{Amount: "-1", Description: &desc}); e != nil {
		t.Fatal(e)
	}
}
func TestMonthValidation(t *testing.T) {
	for _, m := range []string{"", "2026-13", "2026-1", "2026-01-15"} {
		_, _, e := listmovements.Handle(context.Background(), nil, uuid.NewString(), m)
		field(t, e, "month")
	}
	_, _, e := listmovements.Handle(context.Background(), nil, "bad", "2026-01")
	var k *kernel.Error
	if !errors.As(e, &k) || k.Kind != kernel.NotFoundKind {
		t.Fatal(e)
	}
}

func TestValidationPriority(t *testing.T) {
	bad := "no-es-uuid"
	b := createmovement.Body{Amount: "-1", OccurredAt: "2026-01-01", ServiceID: &bad}
	in, err := createmovement.Validate(b)
	if err != nil {
		t.Fatal(err)
	}
	income := &domain.MovementType{AppliesTo: "account", Direction: "income"}
	field(t, domain.CheckRules("bank", income, in), "amount")
	in.Amount = "1"
	field(t, domain.CheckRules("bank", income, in), "service_id")
	in.CreditCardError = domain.Invalid("credit_card_id", "inválido")
	field(t, domain.CheckRules("bank", income, in), "credit_card_id")
}
