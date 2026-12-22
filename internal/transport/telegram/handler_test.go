package telegram

import (
	"errors"
	"strings"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestTelegramErrorMessageRedactsBotToken(t *testing.T) {
	const token = "123456:secret"
	err := errors.New(`Post "https://api.telegram.org/bot123456:secret/getUpdates": unexpected EOF`)

	got := telegramErrorMessage(err, token)
	if strings.Contains(got, token) {
		t.Fatalf("telegramErrorMessage() leaked the bot token: %q", got)
	}
	if !strings.Contains(got, "[redacted]") {
		t.Fatalf("telegramErrorMessage() did not mark the redacted token: %q", got)
	}
}

func TestUserNamePrefersFirstName(t *testing.T) {
	message := &tgbotapi.Message{
		From: &tgbotapi.User{
			FirstName: "Имя",
			UserName:  "username",
		},
	}

	if got := userName(message); got != "Имя" {
		t.Fatalf("userName() = %q, want first name %q", got, "Имя")
	}
}

func TestUserNameFallsBackToUsername(t *testing.T) {
	message := &tgbotapi.Message{
		From: &tgbotapi.User{UserName: "username"},
	}

	if got := userName(message); got != "username" {
		t.Fatalf("userName() = %q, want username %q", got, "username")
	}
}
