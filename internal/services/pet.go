package services

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"hatergotchi/internal/domains/pet"
)

const needDeadlineInterval = time.Minute

type PetService struct {
	repository   pet.Repository
	needInterval time.Duration
}

var petNames = []string{
	"Собака сутулая",
	"Неопознанный шакал",
	"Хмурый кабачок",
	"Барон Обидка",
	"Граф Крошек",
	"Князь грязных носков",
	"Плюшевый вымогатель",
	"Маленький начальник",
	"Капитан Недовольство",
	"Тревожный огурец",
	"Нахальный пельмень",
	"Сэр Не трогай меня",
	"Беспородный стратег",
	"Тапочный бандит",
	"Господин Ну и что",
	"Угрюмый сухарик",
	"Вредный комочек",
	"Почетный бездельник",
	"Диванный хищник",
	"Мелкий душнила",
	"Скандальный хомяк",
	"Профессор обид",
	"Рыцарь пустой миски",
	"Заслуженный вредина",
	"Лорд Последнее предупреждение",
}

func NewPetService(repository pet.Repository, needInterval time.Duration) *PetService {
	return &PetService{repository: repository, needInterval: needInterval}
}

func randomPetName() string {
	return petNames[rand.Intn(len(petNames))]
}

func (s *PetService) GetOrCreateActive(ctx context.Context, userID int64) (*pet.Hatergotchi, bool, error) {
	hatergotchi, err := s.repository.GetActive(ctx, userID)
	if err != nil {
		return nil, false, err
	}
	if hatergotchi != nil {
		return hatergotchi, false, nil
	}
	hatergotchi, err = s.repository.Create(ctx, &pet.Hatergotchi{
		UserID:     userID,
		Name:       randomPetName(),
		Status:     pet.StatusAlive,
		NextNeedAt: time.Now().Add(s.needInterval),
	})
	if err != nil {
		return nil, false, err
	}

	// TODO: тут можно добавить интеграцию по апи с ИИ для генерации фотки петомца

	return hatergotchi, true, nil
}

func (s *PetService) GetActiveByTelegramID(ctx context.Context, telegramID int64) (*pet.Hatergotchi, error) {
	return s.repository.GetActiveByTelegramID(ctx, telegramID)
}

func (s *PetService) InspectCallback(ctx context.Context, telegramID int64, expectedNeed, action pet.Status) (pet.CallbackState, *pet.Hatergotchi, error) {
	if !expectedNeed.IsNeed() || !action.IsNeed() {
		return pet.CallbackUnknown, nil, fmt.Errorf("неизвестный тип потребности")
	}
	p, err := s.repository.GetActiveByTelegramID(ctx, telegramID)
	if err != nil {
		return pet.CallbackUnknown, nil, err
	}
	if p == nil {
		return pet.CallbackUnknown, nil, nil
	}
	if action == pet.StatusSad {
		return pet.CallbackCorrect, p, nil
	}
	if !p.Status.IsNeed() {
		return pet.CallbackUnknown, p, nil
	}
	if p.Status != expectedNeed {
		return pet.CallbackUnknown, p, nil
	}
	if expectedNeed != action {
		return pet.CallbackWrong, p, nil
	}
	return pet.CallbackCorrect, p, nil
}

func (s *PetService) CompleteNeed(ctx context.Context, current *pet.Hatergotchi, expectedNeed pet.Status) (bool, error) {
	if !expectedNeed.IsNeed() {
		return false, fmt.Errorf("неизвестная потребность")
	}
	if current == nil || current.Status != expectedNeed {
		return false, nil
	}
	updated := *current
	updated.Status = pet.StatusAlive
	updated.NextNeedAt = time.Now().Add(s.needInterval)
	updated.NeedDeadlineAt = nil
	updated.NeedWarningCount = 0
	return s.repository.UpdateIfStatus(ctx, &updated, expectedNeed)
}

func (s *PetService) ClaimDueNeeds(ctx context.Context, now time.Time, batchSize int) ([]pet.PetWithTelegram, error) {
	due, err := s.repository.GetDueByNextNeedAt(ctx, pet.StatusAlive, now, batchSize)
	if err != nil {
		return nil, err
	}
	deadline := now.Add(needDeadlineInterval)
	var updateErrors []error
	result := make([]pet.PetWithTelegram, 0, len(due))
	for i := range due {
		due[i].Pet.Status = randomNeed()
		due[i].Pet.NeedDeadlineAt = &deadline
		due[i].Pet.NeedWarningCount = 0
		if err := s.repository.Update(ctx, &due[i].Pet); err != nil {
			updateErrors = append(updateErrors, fmt.Errorf("не удалось обновить питомца %d: %w", due[i].Pet.ID, err))
			continue
		}
		result = append(result, due[i])
	}
	return result, errors.Join(updateErrors...)
}

func (s *PetService) ProcessNeedDeadlines(ctx context.Context, now time.Time, warningsBeforeDeath int) ([]pet.NeedDeadlineUpdate, error) {
	due, err := s.repository.GetDueByNeedDeadline(ctx, pet.AllNeedStatuses(), now)
	if err != nil {
		return nil, err
	}
	result := make([]pet.NeedDeadlineUpdate, 0, len(due))
	nextDeadline := now.Add(needDeadlineInterval)
	var updateErrors []error
	for i := range due {
		update := pet.NeedDeadlineUpdate{
			TelegramID: due[i].TelegramID,
			Need:       due[i].Pet.Status,
		}
		if due[i].Pet.NeedWarningCount >= warningsBeforeDeath {
			due[i].Pet.Status = pet.StatusDead
			due[i].Pet.DateDeath = &now
			due[i].Pet.NeedWarningCount = 0
			due[i].Pet.NeedDeadlineAt = nil
			update.Dead = true
		} else {
			due[i].Pet.NeedWarningCount++
			due[i].Pet.NeedDeadlineAt = &nextDeadline
			update.Warning = due[i].Pet.NeedWarningCount
		}
		if err := s.repository.Update(ctx, &due[i].Pet); err != nil {
			updateErrors = append(updateErrors, fmt.Errorf("не удалось обработать срок потребности питомца %d: %w", due[i].Pet.ID, err))
			continue
		}
		result = append(result, update)
	}
	return result, errors.Join(updateErrors...)
}

func (s *PetService) ProcessSleepSchedule(ctx context.Context, now time.Time) ([]pet.SleepUpdate, error) {
	sleepingHours := isSleepingHours(now)
	var pets []pet.PetWithTelegram
	var err error
	if sleepingHours {
		statuses := append([]pet.Status{pet.StatusAlive}, pet.AllNeedStatuses()...)
		pets, err = s.repository.GetByStatuses(ctx, statuses)
	} else {
		pets, err = s.repository.GetByStatuses(ctx, []pet.Status{pet.StatusSleeping})
	}
	if err != nil {
		return nil, err
	}
	result := make([]pet.SleepUpdate, 0, len(pets))
	deadline := now.Add(needDeadlineInterval)
	var updateErrors []error
	for i := range pets {
		update := pet.SleepUpdate{TelegramID: pets[i].TelegramID, Sleeping: sleepingHours}
		if sleepingHours {
			pets[i].Pet.Status = pet.StatusSleeping
			pets[i].Pet.NeedDeadlineAt = nil
			pets[i].Pet.NeedWarningCount = 0
		} else {
			pets[i].Pet.Status = randomNeed()
			pets[i].Pet.NeedDeadlineAt = &deadline
			pets[i].Pet.NeedWarningCount = 0
			update.PetName = pets[i].Pet.Name
			update.Need = pets[i].Pet.Status
		}
		if err := s.repository.Update(ctx, &pets[i].Pet); err != nil {
			updateErrors = append(updateErrors, fmt.Errorf("не удалось обновить состояние питомца %d: %w", pets[i].Pet.ID, err))
			continue
		}
		result = append(result, update)
	}
	return result, errors.Join(updateErrors...)
}

func randomNeed() pet.Status {
	return randomNeedWith(rand.Intn)
}

func randomNeedWith(intn func(int) int) pet.Status {
	statuses := pet.AllNeedStatuses()
	return statuses[intn(len(statuses))]
}

func isSleepingHours(now time.Time) bool {
	moscow := now.In(time.FixedZone("MSK", 3*60*60))
	return moscow.Hour() >= 22 || moscow.Hour() < 8
}
