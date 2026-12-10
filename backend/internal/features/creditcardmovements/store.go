package creditcardmovements

import (
	"context"
	"errors"
	"fms/internal/features/creditcardmovements/domain"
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
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewStore(p *pgxpool.Pool, q *sqlcgen.Queries) *Store { return &Store{p, q} }
func dbid(v uuid.UUID) pgtype.UUID                        { return pgtype.UUID{Bytes: v, Valid: true} }
func optid(v *uuid.UUID) pgtype.UUID {
	if v == nil {
		return pgtype.UUID{}
	}
	return dbid(*v)
}
func ptrid(v pgtype.UUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	x := uuid.UUID(v.Bytes)
	return &x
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
func convert(r sqlcgen.GetCreditCardMovementRow) domain.Movement {
	return domain.Movement{ID: uuid.UUID(r.ID.Bytes), CreditCardID: uuid.UUID(r.CreditCardID.Bytes), Amount: r.Amount, OccurredAt: r.OccurredAt, MovementTypeID: uuid.UUID(r.MovementTypeID.Bytes), MovementTypeName: r.MovementTypeName, ServiceID: ptrid(r.ServiceID), ServiceName: ptrtext(r.ServiceName), Description: ptrtext(r.Description), CreatedBy: uuid.UUID(r.CreatedBy.Bytes), CreatedByName: r.CreatedByName, AccountMovementID: ptrid(r.AccountMovementID)}
}
func translate(e error) error {
	var p *pgconn.PgError
	if errors.As(e, &p) && p.Code == "23503" && p.ConstraintName == "fk_credit_card_movements_services" {
		return domain.Invalid("service_id", "El servicio no existe")
	}
	return e
}
func (s *Store) get(ctx context.Context, id uuid.UUID) (domain.Movement, error) {
	r, e := s.q.GetCreditCardMovement(ctx, dbid(id))
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Movement{}, kernel.NotFound("Movimiento no encontrado")
	}
	return convert(r), e
}
func (s *Store) ListMovements(ctx context.Context, id uuid.UUID, from, to time.Time) ([]domain.Movement, string, string, error) {
	_, e := s.q.GetCreditCard(ctx, dbid(id))
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, "", "", kernel.NotFound("TDC no encontrada")
	}
	if e != nil {
		return nil, "", "", e
	}
	rows, e := s.q.ListCreditCardMovements(ctx, sqlcgen.ListCreditCardMovementsParams{CreditCardID: dbid(id), OccurredAt: date(from), OccurredAt_2: date(to)})
	if e != nil {
		return nil, "", "", e
	}
	totals, e := s.q.CreditCardMovementTotals(ctx, sqlcgen.CreditCardMovementTotalsParams{CreditCardID: dbid(id), OccurredAt: date(from), OccurredAt_2: date(to)})
	if e != nil {
		return nil, "", "", e
	}
	items := make([]domain.Movement, 0, len(rows))
	for _, r := range rows {
		items = append(items, convert(sqlcgen.GetCreditCardMovementRow(r)))
	}
	return items, totals.Charges, totals.Payments, nil
}
func rules(ctx context.Context, q *sqlcgen.Queries, in domain.Input) error {
	m, e := q.GetMovementType(ctx, dbid(in.MovementTypeID))
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Invalid("movement_type_id", "El tipo no existe")
	}
	if e != nil {
		return e
	}
	return domain.CheckRules(domain.MovementType{AppliesTo: m.AppliesTo, Direction: m.Direction}, in)
}
func (s *Store) CreateMovement(ctx context.Context, card, actor uuid.UUID, in domain.Input) (domain.Movement, error) {
	tx, e := s.pool.Begin(ctx)
	if e != nil {
		return domain.Movement{}, e
	}
	defer tx.Rollback(ctx)
	q := s.q.WithTx(tx)
	_, e = q.GetCreditCard(ctx, dbid(card))
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Movement{}, kernel.NotFound("TDC no encontrada")
	}
	if e != nil {
		return domain.Movement{}, e
	}
	if e = rules(ctx, q, in); e != nil {
		return domain.Movement{}, e
	}
	id := uuid.New()
	e = q.CreateCreditCardMovement(ctx, sqlcgen.CreateCreditCardMovementParams{ID: dbid(id), CreditCardID: dbid(card), Amount: in.Amount, OccurredAt: date(in.OccurredAt), MovementTypeID: dbid(in.MovementTypeID), ServiceID: optid(in.ServiceID), Description: opttext(in.Description), CreatedBy: dbid(actor)})
	if e != nil {
		return domain.Movement{}, translate(e)
	}
	if e = tx.Commit(ctx); e != nil {
		return domain.Movement{}, e
	}
	return s.get(ctx, id)
}
func (s *Store) UpdateMovement(ctx context.Context, id uuid.UUID, in domain.Input) (domain.Movement, error) {
	tx, e := s.pool.Begin(ctx)
	if e != nil {
		return domain.Movement{}, e
	}
	defer tx.Rollback(ctx)
	q := s.q.WithTx(tx)
	link, e := q.GetCreditCardMovementForUpdate(ctx, dbid(id))
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Movement{}, kernel.NotFound("Movimiento no encontrado")
	}
	if e != nil {
		return domain.Movement{}, e
	}
	if link.Valid {
		return domain.Movement{}, kernel.Conflict("Este pago se corrige desde la cuenta", nil)
	}
	if e = rules(ctx, q, in); e != nil {
		return domain.Movement{}, e
	}
	e = q.UpdateCreditCardMovement(ctx, sqlcgen.UpdateCreditCardMovementParams{ID: dbid(id), Amount: in.Amount, OccurredAt: date(in.OccurredAt), MovementTypeID: dbid(in.MovementTypeID), ServiceID: optid(in.ServiceID), Description: opttext(in.Description)})
	if e != nil {
		return domain.Movement{}, translate(e)
	}
	if e = tx.Commit(ctx); e != nil {
		return domain.Movement{}, e
	}
	return s.get(ctx, id)
}
func (s *Store) DeleteMovement(ctx context.Context, id uuid.UUID) error {
	n, e := s.q.DeleteCreditCardMovement(ctx, dbid(id))
	if e != nil {
		return e
	}
	if n > 0 {
		return nil
	}
	_, e = s.q.GetCreditCardMovementLink(ctx, dbid(id))
	if errors.Is(e, pgx.ErrNoRows) {
		return kernel.NotFound("Movimiento no encontrado")
	}
	if e != nil {
		return e
	}
	return kernel.Conflict("Este pago se corrige desde la cuenta", nil)
}
