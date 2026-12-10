package accountmovements

import (
	"context"
	"errors"
	"fms/internal/features/accountmovements/domain"
	"fms/internal/kernel"
	"fms/internal/store/sqlcgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type Store struct {
	pool  *pgxpool.Pool
	q     *sqlcgen.Queries
	begin func(context.Context) (pgx.Tx, error)
}

func NewStore(p *pgxpool.Pool, q *sqlcgen.Queries) *Store {
	return &Store{pool: p, q: q, begin: p.Begin}
}
func dbid(id uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }
func optid(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return dbid(*id)
}
func ptrid(id pgtype.UUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	v := uuid.UUID(id.Bytes)
	return &v
}
func ptrtext(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	return &v.String
}
func opttext(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}
func date(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }
func convert(r sqlcgen.GetAccountMovementRow) domain.Movement {
	return domain.Movement{ID: uuid.UUID(r.ID.Bytes), AccountID: uuid.UUID(r.AccountID.Bytes), Amount: r.Amount, OccurredAt: r.OccurredAt, MovementTypeID: ptrid(r.MovementTypeID), MovementTypeName: ptrtext(r.MovementTypeName), ServiceID: ptrid(r.ServiceID), ServiceName: ptrtext(r.ServiceName), Description: ptrtext(r.Description), CreditCardID: ptrid(r.CreditCardID), CreditCardName: ptrtext(r.CreditCardName), CreatedBy: uuid.UUID(r.CreatedBy.Bytes), CreatedByName: r.CreatedByName}
}
func translate(err error) error {
	var e *pgconn.PgError
	if errors.As(err, &e) && e.Code == "23503" {
		switch e.ConstraintName {
		case "fk_account_movements_services":
			return domain.Invalid("service_id", "El servicio no existe")
		case "fk_account_movements_credit_cards":
			return domain.Invalid("credit_card_id", "La TDC no existe")
		case "fk_account_movements_movement_types":
			return domain.Invalid("movement_type_id", "El tipo no existe")
		}
	}
	return err
}
func (s *Store) get(ctx context.Context, id uuid.UUID) (domain.Movement, error) {
	r, e := s.q.GetAccountMovement(ctx, dbid(id))
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Movement{}, kernel.NotFound("Movimiento no encontrado")
	}
	return convert(r), e
}
func (s *Store) ListMovements(ctx context.Context, id uuid.UUID, from, to time.Time) ([]domain.Movement, string, error) {
	_, e := s.q.GetAccountType(ctx, dbid(id))
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, "", kernel.NotFound("Cuenta no encontrada")
	}
	if e != nil {
		return nil, "", e
	}
	rows, e := s.q.ListAccountMovements(ctx, sqlcgen.ListAccountMovementsParams{AccountID: dbid(id), OccurredAt: date(from), OccurredAt_2: date(to)})
	if e != nil {
		return nil, "", e
	}
	balance, e := s.q.AccountBalance(ctx, dbid(id))
	if e != nil {
		return nil, "", e
	}
	items := make([]domain.Movement, 0, len(rows))
	for _, r := range rows {
		items = append(items, convert(sqlcgen.GetAccountMovementRow(r)))
	}
	return items, balance, nil
}
func rules(ctx context.Context, q *sqlcgen.Queries, account pgtype.UUID, in domain.Input) (*domain.MovementType, error) {
	typ, e := q.GetAccountType(ctx, account)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, kernel.NotFound("Cuenta no encontrada")
	}
	if e != nil {
		return nil, e
	}
	if typ == "cash" {
		return nil, domain.CheckRules(typ, nil, in)
	}
	var mt *domain.MovementType
	if in.MovementTypeID != nil {
		r, e := q.GetMovementType(ctx, optid(in.MovementTypeID))
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, domain.Invalid("movement_type_id", "El tipo no existe")
		}
		if e != nil {
			return nil, e
		}
		mt = &domain.MovementType{AppliesTo: r.AppliesTo, Direction: r.Direction, IsCreditCardPayment: r.IsCreditCardPayment}
	}
	return mt, domain.CheckRules(typ, mt, in)
}
func linked(ctx context.Context, q *sqlcgen.Queries, id, actor pgtype.UUID, in domain.Input, pay bool) error {
	if !pay {
		return q.DeleteLinkedCreditCardMovement(ctx, id)
	}
	n, e := q.UpdateLinkedCreditCardMovement(ctx, sqlcgen.UpdateLinkedCreditCardMovementParams{AccountMovementID: id, CreditCardID: optid(in.CreditCardID), Amount: in.Amount, OccurredAt: date(in.OccurredAt), Description: opttext(in.Description)})
	if e != nil {
		return e
	}
	if n > 0 {
		return nil
	}
	typ, e := q.GetCreditCardPaymentTypeID(ctx)
	if e != nil {
		return e
	}
	return q.InsertLinkedCreditCardMovement(ctx, sqlcgen.InsertLinkedCreditCardMovementParams{ID: dbid(uuid.New()), CreditCardID: optid(in.CreditCardID), Amount: in.Amount, OccurredAt: date(in.OccurredAt), MovementTypeID: typ, Description: opttext(in.Description), CreatedBy: actor, AccountMovementID: id})
}
func (s *Store) CreateMovement(ctx context.Context, account, actor uuid.UUID, in domain.Input) (domain.Movement, error) {
	tx, e := s.begin(ctx)
	if e != nil {
		return domain.Movement{}, e
	}
	defer tx.Rollback(ctx)
	q := s.q.WithTx(tx)
	mt, e := rules(ctx, q, dbid(account), in)
	if e != nil {
		return domain.Movement{}, e
	}
	id := uuid.New()
	e = q.CreateAccountMovement(ctx, sqlcgen.CreateAccountMovementParams{ID: dbid(id), AccountID: dbid(account), Amount: in.Amount, OccurredAt: date(in.OccurredAt), MovementTypeID: optid(in.MovementTypeID), ServiceID: optid(in.ServiceID), CreditCardID: optid(in.CreditCardID), Description: opttext(in.Description), CreatedBy: dbid(actor)})
	if e != nil {
		return domain.Movement{}, translate(e)
	}
	if mt != nil && mt.IsCreditCardPayment {
		if e = linked(ctx, q, dbid(id), dbid(actor), in, true); e != nil {
			return domain.Movement{}, translate(e)
		}
	}
	if e = tx.Commit(ctx); e != nil {
		return domain.Movement{}, e
	}
	return s.get(ctx, id)
}
func (s *Store) UpdateMovement(ctx context.Context, id uuid.UUID, in domain.Input) (domain.Movement, error) {
	tx, e := s.begin(ctx)
	if e != nil {
		return domain.Movement{}, e
	}
	defer tx.Rollback(ctx)
	q := s.q.WithTx(tx)
	old, e := q.GetAccountMovementForUpdate(ctx, dbid(id))
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Movement{}, kernel.NotFound("Movimiento no encontrado")
	}
	if e != nil {
		return domain.Movement{}, e
	}
	mt, e := rules(ctx, q, old.AccountID, in)
	if e != nil {
		return domain.Movement{}, e
	}
	e = q.UpdateAccountMovement(ctx, sqlcgen.UpdateAccountMovementParams{ID: dbid(id), Amount: in.Amount, OccurredAt: date(in.OccurredAt), MovementTypeID: optid(in.MovementTypeID), ServiceID: optid(in.ServiceID), CreditCardID: optid(in.CreditCardID), Description: opttext(in.Description)})
	if e != nil {
		return domain.Movement{}, translate(e)
	}
	if e = linked(ctx, q, dbid(id), old.CreatedBy, in, mt != nil && mt.IsCreditCardPayment); e != nil {
		return domain.Movement{}, translate(e)
	}
	if e = tx.Commit(ctx); e != nil {
		return domain.Movement{}, e
	}
	return s.get(ctx, id)
}
func (s *Store) DeleteMovement(ctx context.Context, id uuid.UUID) error {
	n, e := s.q.DeleteAccountMovement(ctx, dbid(id))
	if e != nil {
		return e
	}
	if n == 0 {
		return kernel.NotFound("Movimiento no encontrado")
	}
	return nil
}
