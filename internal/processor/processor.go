package processor

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"hatergotchi/internal/services"
	"hatergotchi/internal/views"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Processor struct {
	users     *services.UserService
	pets      *services.PetService
	bot       *tgbotapi.BotAPI
	logger    *log.Logger
	interval  time.Duration
	batchSize int
}

const warningsBeforeDeath = 3

func New(users *services.UserService, pets *services.PetService, bot *tgbotapi.BotAPI, logger *log.Logger, interval time.Duration, batchSize int) *Processor {
	return &Processor{
		users: users, pets: pets, bot: bot, logger: logger,
		interval: interval, batchSize: batchSize,
	}
}

func (p *Processor) Run(ctx context.Context) {
	p.runOnce(ctx)
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.runOnce(ctx)
		}
	}
}

func (p *Processor) runOnce(ctx context.Context) {
	now := time.Now()
	sleepUpdates, err := p.pets.ProcessSleepSchedule(ctx, now)
	if err != nil {
		p.logger.Printf("не удалось обновить состояние сна питомцев: %v", err)
	}
	for _, update := range sleepUpdates {
		var msg tgbotapi.MessageConfig
		if update.Sleeping {
			msg = tgbotapi.NewMessage(update.TelegramID, views.Bedtime())
		} else {
			msg = views.NeedMessage(update.TelegramID, update.PetName, update.Need)
		}
		if err := p.send(ctx, update.TelegramID, msg); err != nil {
			p.logger.Printf("не удалось отправить сообщение о сне или новой потребности (telegram_id=%d): %v", update.TelegramID, err)
		}
	}

	due, err := p.pets.ClaimDueNeeds(ctx, now, p.batchSize)
	if err != nil {
		p.logger.Printf("не удалось получить питомцев с наступившей потребностью: %v", err)
	}
	for _, item := range due {
		msg := views.NeedMessage(item.TelegramID, item.Pet.Name, item.Pet.Status)
		if err := p.send(ctx, item.TelegramID, msg); err != nil {
			p.logger.Printf("не удалось отправить сообщение о потребности (telegram_id=%d): %v", item.TelegramID, err)
		}
	}

	dueWarnings, err := p.pets.ProcessNeedDeadlines(ctx, now, warningsBeforeDeath)
	if err != nil {
		p.logger.Printf("не удалось обработать сроки потребностей: %v", err)
	}
	for _, item := range dueWarnings {
		var msg tgbotapi.MessageConfig
		if item.Dead {
			msg = tgbotapi.NewMessage(item.TelegramID, views.Death())
		} else {
			msg = views.NeedWarningMessage(item.TelegramID, item.Need, item.Warning)
		}
		if err := p.send(ctx, item.TelegramID, msg); err != nil {
			if item.Dead {
				p.logger.Printf("не удалось отправить сообщение о смерти (telegram_id=%d): %v", item.TelegramID, err)
			} else {
				p.logger.Printf("не удалось отправить напоминание (telegram_id=%d, попытка=%d): %v", item.TelegramID, item.Warning, err)
			}
		}
	}
}

func (p *Processor) send(ctx context.Context, telegramID int64, msg tgbotapi.MessageConfig) error {
	if _, err := p.bot.Send(msg); err != nil {
		if !isBlockedByUser(err) {
			return err
		}
		if deleteErr := p.users.DeleteByTelegramID(ctx, telegramID); deleteErr != nil {
			return fmt.Errorf("не удалось удалить пользователя и питомцев после блокировки: %w", errors.Join(err, deleteErr))
		}
		p.logger.Printf("пользователь заблокировал бота, удалены пользователь и питомцы (telegram_id=%d)", telegramID)
	}
	return nil
}

func isBlockedByUser(err error) bool {
	var telegramError *tgbotapi.Error
	return errors.As(err, &telegramError) &&
		telegramError.Code == http.StatusForbidden &&
		strings.Contains(strings.ToLower(telegramError.Message), "blocked by the user")
}
