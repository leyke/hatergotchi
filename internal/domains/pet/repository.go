package pet

import (
	"context"
	"time"
)

type Repository interface {
	GetActive(ctx context.Context, userID int64) (*Hatergotchi, error)
	GetActiveByTelegramID(ctx context.Context, telegramID int64) (*Hatergotchi, error)
	GetDueByNextNeedAt(ctx context.Context, status Status, before time.Time, limit int) ([]PetWithTelegram, error)
	GetDueByNeedDeadline(ctx context.Context, statuses []Status, before time.Time) ([]PetWithTelegram, error)
	GetByStatuses(ctx context.Context, statuses []Status) ([]PetWithTelegram, error)
	Create(ctx context.Context, p *Hatergotchi) (*Hatergotchi, error)
	Update(ctx context.Context, p *Hatergotchi) error
	UpdateIfStatus(ctx context.Context, p *Hatergotchi, expectedStatus Status) (bool, error)
}
