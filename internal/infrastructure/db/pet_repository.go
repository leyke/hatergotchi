package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"hatergotchi/internal/domains/pet"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var petColumns = []string{
	"id",
	"user_id",
	"name",
	"status",
	"date_reg",
	"date_death",
	"next_need_at",
	"need_deadline_at",
	"need_warning_count",
}

var petColumnsWithAlias = []string{
	"h.id",
	"h.user_id",
	"h.name",
	"h.status",
	"h.date_reg",
	"h.date_death",
	"h.next_need_at",
	"h.need_deadline_at",
	"h.need_warning_count",
}

var petWithTelegramColumns = append(append([]string(nil), petColumnsWithAlias...), "u.tg_id")

type PetRepository struct {
	db *pgxpool.Pool
}

func NewPetRepository(db *pgxpool.Pool) *PetRepository {
	return &PetRepository{db: db}
}

func (r *PetRepository) GetActive(ctx context.Context, userID int64) (*pet.Hatergotchi, error) {
	query := psql.Select(petColumns...).
		From("hatergotchi").
		Where(sq.Eq{"user_id": userID}).
		Where(sq.NotEq{"status": pet.StatusDead}).
		OrderBy("id DESC").
		Limit(1)
	return r.get(ctx, query)
}

func (r *PetRepository) GetActiveByTelegramID(ctx context.Context, telegramID int64) (*pet.Hatergotchi, error) {
	query := psql.Select(petColumnsWithAlias...).
		From("hatergotchi h").
		Join("users u ON u.id=h.user_id").
		Where(sq.Eq{"u.tg_id": telegramID}).
		Where(sq.NotEq{"h.status": pet.StatusDead}).
		OrderBy("h.id DESC").
		Limit(1)
	return r.get(ctx, query)
}

func (r *PetRepository) Create(ctx context.Context, p *pet.Hatergotchi) (*pet.Hatergotchi, error) {
	query := psql.Insert("hatergotchi").
		Columns("user_id", "name", "status", "next_need_at").
		Values(p.UserID, p.Name, p.Status, p.NextNeedAt).
		Suffix("RETURNING " + strings.Join(petColumns, ","))
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow(ctx, sql, args...).Scan(
		&p.ID, &p.UserID, &p.Name, &p.Status, &p.DateReg, &p.DateDeath,
		&p.NextNeedAt, &p.NeedDeadlineAt, &p.NeedWarningCount,
	)
	return p, err
}

func (r *PetRepository) UpdateIfStatus(ctx context.Context, p *pet.Hatergotchi, expectedStatus pet.Status) (bool, error) {
	query := psql.Update("hatergotchi").
		Set("status", p.Status).
		Set("date_death", p.DateDeath).
		Set("next_need_at", p.NextNeedAt).
		Set("need_deadline_at", p.NeedDeadlineAt).
		Set("need_warning_count", p.NeedWarningCount).
		Where(sq.Eq{"id": p.ID}).
		Where(sq.Eq{"status": expectedStatus})
	sql, args, err := query.ToSql()
	if err != nil {
		return false, err
	}
	tag, err := r.db.Exec(ctx, sql, args...)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (r *PetRepository) Update(ctx context.Context, p *pet.Hatergotchi) error {
	query := psql.Update("hatergotchi").
		Set("status", p.Status).
		Set("date_death", p.DateDeath).
		Set("next_need_at", p.NextNeedAt).
		Set("need_deadline_at", p.NeedDeadlineAt).
		Set("need_warning_count", p.NeedWarningCount).
		Where(sq.Eq{"id": p.ID})
	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}
	tag, err := r.db.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("питомец %d не найден для обновления", p.ID)
	}
	return nil
}

func (r *PetRepository) GetDueByNextNeedAt(ctx context.Context, status pet.Status, before time.Time, limit int) ([]pet.PetWithTelegram, error) {
	if limit < 0 {
		return nil, fmt.Errorf("лимит выборки не может быть отрицательным: %d", limit)
	}
	query := psql.Select(petWithTelegramColumns...).
		From("hatergotchi h").
		Join("users u ON u.id=h.user_id").
		Where(sq.Eq{"h.status": status}).
		Where(sq.LtOrEq{"h.next_need_at": before}).
		OrderBy("h.next_need_at").
		Limit(uint64(limit))
	return r.list(ctx, query)
}

func (r *PetRepository) GetDueByNeedDeadline(ctx context.Context, statuses []pet.Status, before time.Time) ([]pet.PetWithTelegram, error) {
	query := psql.Select(petWithTelegramColumns...).
		From("hatergotchi h").
		Join("users u ON u.id=h.user_id").
		Where(sq.Eq{"h.status": statusValues(statuses)}).
		Where(sq.LtOrEq{"h.need_deadline_at": before}).
		OrderBy("h.need_deadline_at", "h.id")
	return r.list(ctx, query)
}

func (r *PetRepository) GetByStatuses(ctx context.Context, statuses []pet.Status) ([]pet.PetWithTelegram, error) {
	query := psql.Select(petWithTelegramColumns...).
		From("hatergotchi h").
		Join("users u ON u.id=h.user_id").
		Where(sq.Eq{"h.status": statusValues(statuses)}).
		OrderBy("h.id")
	return r.list(ctx, query)
}

func (r *PetRepository) get(ctx context.Context, query sq.SelectBuilder) (*pet.Hatergotchi, error) {
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	p := &pet.Hatergotchi{}
	err = r.db.QueryRow(ctx, sql, args...).Scan(
		&p.ID, &p.UserID, &p.Name, &p.Status, &p.DateReg, &p.DateDeath,
		&p.NextNeedAt, &p.NeedDeadlineAt, &p.NeedWarningCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PetRepository) list(ctx context.Context, query sq.SelectBuilder) ([]pet.PetWithTelegram, error) {
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]pet.PetWithTelegram, 0)
	for rows.Next() {
		var item pet.PetWithTelegram
		if err := rows.Scan(
			&item.Pet.ID, &item.Pet.UserID, &item.Pet.Name, &item.Pet.Status,
			&item.Pet.DateReg, &item.Pet.DateDeath, &item.Pet.NextNeedAt,
			&item.Pet.NeedDeadlineAt, &item.Pet.NeedWarningCount, &item.TelegramID,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

var _ pet.Repository = (*PetRepository)(nil)

func statusValues(statuses []pet.Status) []string {
	values := make([]string, len(statuses))
	for i, status := range statuses {
		values[i] = string(status)
	}
	return values
}
