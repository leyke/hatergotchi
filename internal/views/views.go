package views

import (
	"fmt"
	"html"
	"math/rand"

	"hatergotchi/internal/domains/pet"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Welcome(userName, petName string) string {
	return fmt.Sprintf("Привет, %s. Тебе достался питомец по имени «%s». Не смей скучать и не дай ему умереть от твоего безразличия.", userName, petName)
}

func State(name string, status pet.Status) string {
	if status == pet.StatusSleeping {
		return fmt.Sprintf("У тебя есть «%s». Он спит и просит не устраивать цирк до утра.", name)
	}
	if status.IsNeed() {
		return Need(name, status)
	}
	return fmt.Sprintf("У тебя живой Хейтерготчи по имени %s. Пока он жив, но это не значит, что он доволен тобой.", name)
}

func WhatsUp(name string, status pet.Status) string {
	if status.IsNeed() {
		return Need(name, status)
	}
	if status == pet.StatusSleeping {
		return fmt.Sprintf("«%s» спит. Загляни после 08:00 по Москве.", name)
	}
	return fmt.Sprintf("«%s» сейчас ничего не требует. Не привыкай.", name)
}

func WhatsUpMessage(chatID int64, name string, status pet.Status) tgbotapi.MessageConfig {
	msg := tgbotapi.NewMessage(chatID, WhatsUp(name, status))
	if status == pet.StatusAlive {
		msg.ReplyMarkup = ActionKeyboard(pet.StatusSad)
	}
	return msg
}

func NoActivePet() string {
	return "У тебя сейчас нет живого Хейтерготчи. Напиши /start, чтобы завести нового."
}

func Bedtime() string {
	return "Всё я спать"
}

func Need(petName string, need pet.Status) string {
	return fmt.Sprintf("%s\n%s", petName, needText(need))
}

func needText(need pet.Status) string {
	forms := map[pet.Status][]string{
		pet.StatusHungry: {
			"Ну что, гений, я тут сижу без еды, а ты опять занят своими великими делами?",
			"Мой желудок ведет переговоры с пустотой. Накорми меня, и сделай это быстро.",
		},
		pet.StatusDirty: {
			"Я не хочу вдаваться в детали, но тут уже неприятно. Подмой меня!",
			"Кажется, я превратил свое жилище в экспериментальную грязелабораторию.",
		},
		pet.StatusSad: {
			"Мне грустно. Купи мне что-нибудь на Авито, раз уж сам ничего интересного не придумал.",
			"Даже нахалу иногда нужен подарок. Купи чото, пока я не обиделся окончательно.",
		},
		pet.StatusWantsToSell: {
			"Я создал произведение искусства из мусора и твоего терпения. Продай это на Авито!",
			"Моя поделка готова шокировать инвесторов. Несите его на Авито.",
		},
	}
	options := forms[need]
	return options[rand.Intn(len(options))]
}

func NeedMessage(chatID int64, petName string, need pet.Status) tgbotapi.MessageConfig {
	msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("<b>%s</b>\n%s", html.EscapeString(petName), needText(need)))
	msg.ParseMode = tgbotapi.ModeHTML
	msg.ReplyMarkup = ActionKeyboard(need)
	return msg
}

func NeedWarningMessage(chatID int64, need pet.Status, attempt int) tgbotapi.MessageConfig {
	msg := tgbotapi.NewMessage(chatID, NeedWarning(attempt))
	msg.ReplyMarkup = ActionKeyboard(need)
	return msg
}

func WrongAction() string {
	options := []string{
		"Ты опять все делаешь не так. Питомец продолжает ждать нормального решения.",
		"Поздравляю: это кнопка, а не работающая помощь. Попробуй правильную.",
		"Я просил помощи, а ты устроил мне квест «тыкай наугад». Бонусный уровень — моя обида.",
	}
	return options[rand.Intn(len(options))]
}

func Success(need pet.Status) string {
	forms := map[pet.Status]string{
		pet.StatusHungry:      "Еда принята. На секунду ты перестал быть бесполезным.",
		pet.StatusDirty:       "Теперь я чистенький. Не сиди и не портите момент.",
		pet.StatusSad:         "Настроение поднялось. Не надолго, но уже что-то.",
		pet.StatusWantsToSell: "Поделка отправлена на продажу. Шанс стать богаче в этой системе есть.",
	}
	return forms[need]
}

func AlreadyProcessed() string {
	return "Мне ничего не нада ща"
}

func Death() string {
	options := []string{
		"Все сдох. Твое отсутствие внимания оказалось фатальным. Можешь завести нового Хейтерготчи.",
		"Никакой ты не друг. Я ушел в вечный офлайн. Новый питомец доступен после /start.",
	}
	return options[rand.Intn(len(options))]
}

func NeedWarning(attempt int) string {
	switch attempt {
	case 1:
		return "Ща сдохну. Я предупредил тебя один раз."
	case 2:
		return "Вот щас точно сдохну. Ты еще не нажал нужную кнопку."
	case 3:
		return "Еще чуть-чуть и все. Это последнее предупреждение."
	default:
		return Death()
	}
}

func Gift(url string) string {
	return fmt.Sprintf("Спасибо за %s, но хз зачем это.", url)
}

func GiftWithoutResolvingNeed(url string) string {
	return fmt.Sprintf("Пасеба, но я все равно не рад.\n\n🔗 %s", url)
}

func SaleStub() string {
	return "Поделка отправлена на Авито. Интеграция пока заглушка, но я все равно рад. Пока что..."
}

func IntegrationError() string {
	return "Произошла ошибка внешней интеграции. Действие не выполнено."
}

func ActionKeyboard(expectedNeed pet.Status) tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		[]tgbotapi.InlineKeyboardButton{
			tgbotapi.NewInlineKeyboardButtonData("🍔 Накормить", callbackData(expectedNeed, pet.StatusHungry)),
			tgbotapi.NewInlineKeyboardButtonData("🚿 Подмыть", callbackData(expectedNeed, pet.StatusDirty)),
		},
		[]tgbotapi.InlineKeyboardButton{
			tgbotapi.NewInlineKeyboardButtonData("🎁 Подарить подарок с Авито", callbackData(expectedNeed, pet.StatusSad)),
		},
		[]tgbotapi.InlineKeyboardButton{
			tgbotapi.NewInlineKeyboardButtonData("💰 Продать на Авито", callbackData(expectedNeed, pet.StatusWantsToSell)),
		},
	)
}

func callbackData(expectedNeed, action pet.Status) string {
	return fmt.Sprintf("need:%s|action:%s", expectedNeed, action)
}
