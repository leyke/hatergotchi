package db

import (
	"context"
	"errors"

	"hatergotchi/internal/domains/user"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	sq "github.com/Masterminds/squirrel"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByTelegramID(ctx context.Context, telegramID int64) (*user.User, error) {
	query := psql.Select("id", "name", "tg_id", "date_reg").
		From("users").
		Where(sq.Eq{"tg_id": telegramID})
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	u := &user.User{}
	err = r.db.QueryRow(ctx, sql, args...).Scan(&u.ID, &u.Name, &u.TelegramID, &u.DateReg)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepository) Create(ctx context.Context, u *user.User) (*user.User, error) {
	query := psql.Insert("users").
		Columns("name", "tg_id").
		Values(u.Name, u.TelegramID).
		Suffix("RETURNING id,name,tg_id,date_reg")
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRow(ctx, sql, args...).Scan(&u.ID, &u.Name, &u.TelegramID, &u.DateReg)
	return u, err
}

func (r *UserRepository) DeleteByTelegramID(ctx context.Context, telegramID int64) error {
	query := psql.Delete("users").Where(sq.Eq{"tg_id": telegramID})
	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, sql, args...)
	return err
}

var _ user.Repository = (*UserRepository)(nil)
