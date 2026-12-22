package services

import (
	"context"

	"hatergotchi/internal/domains/user"
)

type UserService struct {
	repository user.Repository
}

func NewUserService(repository user.Repository) *UserService {
	return &UserService{repository: repository}
}

func (s *UserService) GetOrCreate(ctx context.Context, telegramID int64, name string) (*user.User, error) {
	existing, err := s.repository.GetByTelegramID(ctx, telegramID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}
	return s.repository.Create(ctx, &user.User{
		Name:       name,
		TelegramID: telegramID,
	})
}

func (s *UserService) DeleteByTelegramID(ctx context.Context, telegramID int64) error {
	return s.repository.DeleteByTelegramID(ctx, telegramID)
}
