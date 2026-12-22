package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"hatergotchi/internal/config"
	"hatergotchi/internal/infrastructure/avito"
	"hatergotchi/internal/infrastructure/db"
	"hatergotchi/internal/processor"
	"hatergotchi/internal/services"
	"hatergotchi/internal/transport/telegram"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	logger    *log.Logger
	database  *pgxpool.Pool
	bot       *tgbotapi.BotAPI
	handler   *telegram.Handler
	processor *processor.Processor
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	closeOnce sync.Once
}

func InitApp(ctx context.Context, cfg config.Config) (*App, error) {
	if cfg.Telegram.Token == "" {
		return nil, fmt.Errorf("не задана обязательная переменная TELEGRAM_TOKEN")
	}

	avitoClient, err := avito.New(cfg.Avito)
	if err != nil {
		return nil, fmt.Errorf("неверная конфигурация Авито: %w", err)
	}

	database, err := db.New(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("не удалось подключиться к PostgreSQL: %w", err)
	}

	bot, err := tgbotapi.NewBotAPIWithClient(
		cfg.Telegram.Token,
		tgbotapi.APIEndpoint,
		&http.Client{Timeout: 40 * time.Second},
	)
	if err != nil {
		database.Close()
		return nil, fmt.Errorf("не удалось создать Telegram-бота: %w", err)
	}
	bot.Debug = cfg.Telegram.Debug

	logger := log.New(os.Stdout, "hatergotchi: ", log.Ldate|log.Ltime|log.Lshortfile)
	userRepository := db.NewUserRepository(database)
	petRepository := db.NewPetRepository(database)
	userService := services.NewUserService(userRepository)
	petService := services.NewPetService(petRepository, cfg.NeedInterval)
	handler := telegram.NewHandler(bot, userService, petService, avitoClient, logger)
	background := processor.New(
		userService,
		petService,
		bot,
		logger,
		cfg.Processor.Interval,
		cfg.Processor.BatchSize,
	)

	return &App{
		logger:    logger,
		database:  database,
		bot:       bot,
		handler:   handler,
		processor: background,
	}, nil
}

func (a *App) Run(ctx context.Context) {
	runCtx, cancel := context.WithCancel(ctx)
	a.cancel = cancel
	a.wg.Add(2)
	go func() {
		defer a.wg.Done()
		a.handler.Run(runCtx)
	}()
	go func() {
		defer a.wg.Done()
		a.processor.Run(runCtx)
	}()
	a.logger.Printf("бот запущен: @%s", a.bot.Self.UserName)
}

func (a *App) Close() {
	a.closeOnce.Do(func() {
		if a.cancel != nil {
			a.cancel()
		}
		a.wg.Wait()
		if a.database != nil {
			a.database.Close()
		}
		a.logger.Print("работа бота завершена")
	})
}
