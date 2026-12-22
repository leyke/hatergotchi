package views

import (
	"strings"
	"testing"

	"hatergotchi/internal/domains/pet"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestNeedMessageIncludesAllActionButtons(t *testing.T) {
	actions := []pet.Status{
		pet.StatusHungry,
		pet.StatusDirty,
		pet.StatusSad,
		pet.StatusWantsToSell,
	}

	for _, need := range pet.AllNeedStatuses() {
		msg := NeedMessage(123, "Хейтерготчи", need)
		keyboard, ok := msg.ReplyMarkup.(tgbotapi.InlineKeyboardMarkup)
		if !ok {
			t.Fatalf("need %q message does not contain an inline keyboard", need)
		}
		if len(keyboard.InlineKeyboard) != 3 {
			t.Fatalf("need %q message has %d button rows, want 3", need, len(keyboard.InlineKeyboard))
		}
		for row, want := range []int{2, 1, 1} {
			if len(keyboard.InlineKeyboard[row]) != want {
				t.Fatalf("need %q row %d has %d buttons, want %d", need, row, len(keyboard.InlineKeyboard[row]), want)
			}
		}
		buttonRows := []int{0, 0, 1, 2}
		buttonColumns := []int{0, 1, 0, 0}
		for i, action := range actions {
			button := keyboard.InlineKeyboard[buttonRows[i]][buttonColumns[i]]
			if button.CallbackData == nil || *button.CallbackData != callbackData(need, action) {
				t.Errorf("need %q button %d has callback %v, want %q", need, i, button.CallbackData, callbackData(need, action))
			}
		}
	}
}

func TestNeedMessageBoldlyEscapesPetName(t *testing.T) {
	msg := NeedMessage(123, "Хейтер & <готчи>", pet.StatusHungry)
	if msg.ParseMode != tgbotapi.ModeHTML {
		t.Fatalf("parse mode = %q, want HTML", msg.ParseMode)
	}
	if !strings.HasPrefix(msg.Text, "<b>Хейтер &amp; &lt;готчи&gt;</b>\n") {
		t.Fatalf("message text does not start with the escaped bold pet name: %q", msg.Text)
	}
}

func TestWhatsUpMessageIncludesActionKeyboardWhenNoNeed(t *testing.T) {
	msg := WhatsUpMessage(123, "Хейтерготчи", pet.StatusAlive)
	if msg.Text != "«Хейтерготчи» сейчас ничего не требует. Не привыкай." {
		t.Fatalf("message text = %q", msg.Text)
	}
	keyboard, ok := msg.ReplyMarkup.(tgbotapi.InlineKeyboardMarkup)
	if !ok {
		t.Fatal("message does not contain an inline keyboard")
	}
	if len(keyboard.InlineKeyboard) != 3 {
		t.Fatalf("keyboard has %d rows, want 3", len(keyboard.InlineKeyboard))
	}
}

func TestNeedWarningMessageIncludesActionKeyboard(t *testing.T) {
	msg := NeedWarningMessage(123, pet.StatusHungry, 1)
	if msg.Text != NeedWarning(1) {
		t.Fatalf("warning text = %q, want %q", msg.Text, NeedWarning(1))
	}
	keyboard, ok := msg.ReplyMarkup.(tgbotapi.InlineKeyboardMarkup)
	if !ok {
		t.Fatal("warning message does not contain an inline keyboard")
	}
	if len(keyboard.InlineKeyboard) != 3 {
		t.Fatalf("warning keyboard has %d rows, want 3", len(keyboard.InlineKeyboard))
	}
}

func TestGiftIncludesListingURL(t *testing.T) {
	const itemURL = "https://www.avito.ru/moskva/lichnye_veschi/item_123456789"
	if got, want := Gift(itemURL), "Спасибо за "+itemURL+", но хз зачем это."; got != want {
		t.Fatalf("Gift() = %q, want %q", got, want)
	}
}
