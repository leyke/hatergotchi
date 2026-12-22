package telegram

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"hatergotchi/internal/domains/pet"
	"hatergotchi/internal/infrastructure/avito"
	"hatergotchi/internal/services"
	"hatergotchi/internal/views"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	bot    *tgbotapi.BotAPI
	users  *services.UserService
	pets   *services.PetService
	avito  *avito.Client
	logger *log.Logger
	wg     sync.WaitGroup
}

func NewHandler(bot *tgbotapi.BotAPI, users *services.UserService, pets *services.PetService, avitoClient *avito.Client, logger *log.Logger) *Handler {
	return &Handler{bot: bot, users: users, pets: pets, avito: avitoClient, logger: logger}
}

func (h *Handler) Run(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30
	retryDelay := 3 * time.Second
	for ctx.Err() == nil {
		updates, err := h.bot.GetUpdates(u)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			h.logger.Printf("не удалось получить обновления Telegram, повтор через %s: %s",
				retryDelay, telegramErrorMessage(err, h.bot.Token))
			if !waitForRetry(ctx, retryDelay) {
				break
			}
			retryDelay = nextRetryDelay(retryDelay)
			continue
		}
		retryDelay = 3 * time.Second

		for _, update := range updates {
			if update.UpdateID < u.Offset {
				continue
			}
			u.Offset = update.UpdateID + 1
			h.wg.Add(1)
			go func(update tgbotapi.Update) {
				defer h.wg.Done()
				h.dispatch(ctx, update)
			}(update)
		}
	}
	h.wg.Wait()
}

func waitForRetry(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func nextRetryDelay(delay time.Duration) time.Duration {
	const maxRetryDelay = 30 * time.Second
	if delay >= maxRetryDelay/2 {
		return maxRetryDelay
	}
	return delay * 2
}

func telegramErrorMessage(err error, token string) string {
	message := err.Error()
	if token != "" {
		message = strings.ReplaceAll(message, token, "[redacted]")
	}
	return message
}

func (h *Handler) dispatch(ctx context.Context, update tgbotapi.Update) {
	if update.CallbackQuery != nil {
		h.handleCallback(ctx, update.CallbackQuery)
		return
	}
	if update.Message == nil {
		return
	}
	if !update.Message.IsCommand() {
		return
	}

	switch update.Message.Command() {
	case "start":
		u, err := h.users.GetOrCreate(ctx, update.Message.Chat.ID, userName(update.Message))
		if err != nil {
			h.send(update.Message.Chat.ID, views.IntegrationError())
			h.logger.Printf("не удалось найти или создать пользователя: %v", err)
			return
		}
		p, created, err := h.pets.GetOrCreateActive(ctx, u.ID)
		if err != nil {
			h.send(update.Message.Chat.ID, views.IntegrationError())
			h.logger.Printf("не удалось найти или создать активного питомца: %v", err)
			return
		}
		if created {
			h.send(update.Message.Chat.ID, views.Welcome(u.Name, p.Name))
		} else if p.Status.IsNeed() {
			msg := views.NeedMessage(update.Message.Chat.ID, p.Name, p.Status)
			if _, err := h.bot.Send(msg); err != nil {
				h.logger.Printf("не удалось отправить состояние питомца (telegram_id=%d): %v", update.Message.Chat.ID, err)
			}
		} else {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, views.State(p.Name, p.Status))
			if _, err := h.bot.Send(msg); err != nil {
				h.logger.Printf("не удалось отправить состояние питомца (telegram_id=%d): %v", update.Message.Chat.ID, err)
			}
		}
	case "whatsup":
		h.handleWhatsUp(ctx, update.Message.Chat.ID)
	}
}

func (h *Handler) handleWhatsUp(ctx context.Context, telegramID int64) {
	p, err := h.pets.GetActiveByTelegramID(ctx, telegramID)
	if err != nil {
		h.send(telegramID, views.IntegrationError())
		h.logger.Printf("не удалось получить текущее состояние питомца (telegram_id=%d): %v", telegramID, err)
		return
	}
	if p == nil {
		h.send(telegramID, views.NoActivePet())
		return
	}

	if p.Status.IsNeed() {
		msg := views.NeedMessage(telegramID, p.Name, p.Status)
		if _, err := h.bot.Send(msg); err != nil {
			h.logger.Printf("не удалось отправить текущее состояние питомца (telegram_id=%d): %v", telegramID, err)
		}
		return
	}
	msg := views.WhatsUpMessage(telegramID, p.Name, p.Status)
	if _, err := h.bot.Send(msg); err != nil {
		h.logger.Printf("не удалось отправить текущее состояние питомца (telegram_id=%d): %v", telegramID, err)
	}
}

func userName(message *tgbotapi.Message) string {
	if message.From != nil {
		if message.From.FirstName != "" {
			return message.From.FirstName
		}
		if message.From.UserName != "" {
			return message.From.UserName
		}
	}
	return "Пользователь"
}

func (h *Handler) handleCallback(ctx context.Context, query *tgbotapi.CallbackQuery) {
	if query.Message == nil {
		return
	}
	answer := tgbotapi.NewCallback(query.ID, "")
	if _, err := h.bot.Request(answer); err != nil {
		h.logger.Printf("не удалось подтвердить нажатие кнопки: %v", err)
	}

	expectedNeed, action, ok := callbackNeeds(query.Data)
	if !ok {
		h.send(query.Message.Chat.ID, views.AlreadyProcessed())
		return
	}
	state, p, err := h.pets.InspectCallback(ctx, query.From.ID, expectedNeed, action)
	if err != nil {
		h.send(query.Message.Chat.ID, views.IntegrationError())
		h.logger.Printf("не удалось проверить действие питомца: %v", err)
		return
	}
	if state == pet.CallbackUnknown {
		h.send(query.Message.Chat.ID, views.AlreadyProcessed())
		return
	}
	if state == pet.CallbackWrong {
		h.send(query.Message.Chat.ID, views.WrongAction())
		return
	}
	if p == nil {
		h.send(query.Message.Chat.ID, views.AlreadyProcessed())
		return
	}

	if action == pet.StatusSad {
		itemURL := h.avito.RandomProductURL()
		if p.Status == pet.StatusSad {
			completed, err := h.pets.CompleteNeed(ctx, p, pet.StatusSad)
			if err != nil {
				h.send(query.Message.Chat.ID, views.IntegrationError())
				h.logger.Printf("не удалось завершить потребность питомца после получения подарка: %v", err)
				return
			}
			if !completed {
				h.send(query.Message.Chat.ID, views.AlreadyProcessed())
				return
			}
			h.send(query.Message.Chat.ID, views.Gift(itemURL))
			h.send(query.Message.Chat.ID, views.Success(pet.StatusSad))
		} else {
			h.send(query.Message.Chat.ID, views.GiftWithoutResolvingNeed(itemURL))
		}
		return
	}

	if expectedNeed == pet.StatusWantsToSell {
		if err := avito.SellSomething(ctx, struct{}{}); err != nil {
			h.send(query.Message.Chat.ID, views.IntegrationError())
			h.logger.Printf("не удалось отправить поделку на Авито: %v", err)
			return
		}
		completed, err := h.pets.CompleteNeed(ctx, p, expectedNeed)
		if err != nil {
			h.send(query.Message.Chat.ID, views.IntegrationError())
			h.logger.Printf("не удалось завершить потребность в продаже поделки: %v", err)
			return
		}
		if !completed {
			h.send(query.Message.Chat.ID, views.AlreadyProcessed())
			return
		}
		h.send(query.Message.Chat.ID, views.SaleStub())
		return
	}

	completed, err := h.pets.CompleteNeed(ctx, p, expectedNeed)
	if err != nil {
		h.send(query.Message.Chat.ID, views.IntegrationError())
		h.logger.Printf("не удалось завершить потребность питомца: %v", err)
		return
	}
	if !completed {
		h.send(query.Message.Chat.ID, views.AlreadyProcessed())
		return
	}
	h.send(query.Message.Chat.ID, views.Success(action))
}

func callbackNeeds(data string) (pet.Status, pet.Status, bool) {
	parts := strings.Split(data, "|")
	if len(parts) != 2 {
		return "", "", false
	}
	expectedNeed, ok := needFromCallbackPart(parts[0], "need:")
	if !ok {
		return "", "", false
	}
	action, ok := needFromCallbackPart(parts[1], "action:")
	if !ok {
		return "", "", false
	}
	return expectedNeed, action, true
}

func needFromCallbackPart(part, prefix string) (pet.Status, bool) {
	need := pet.Status(strings.TrimPrefix(part, prefix))
	if !need.IsNeed() || !strings.HasPrefix(part, prefix) {
		return "", false
	}
	return need, true
}

func (h *Handler) send(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := h.bot.Send(msg); err != nil {
		h.logger.Printf("не удалось отправить сообщение в Telegram (chat_id=%d): %v", chatID, err)
	}
}
