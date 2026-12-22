package user

import "context"

type Repository interface {
	GetByTelegramID(ctx context.Context, telegramID int64) (*User, error)
	Create(ctx context.Context, u *User) (*User, error)
	DeleteByTelegramID(ctx context.Context, telegramID int64) error
}
