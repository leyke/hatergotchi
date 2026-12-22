package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"hatergotchi/internal/app"
	"hatergotchi/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	if cfg.Telegram.Token == "" {
		log.Fatal("не задана обязательная переменная TELEGRAM_TOKEN")
	}

	container, err := app.InitApp(ctx, cfg)
	if err != nil {
		log.Fatalf("не удалось запустить приложение: %v", err)
	}
	container.Run(ctx)
	<-ctx.Done()
	container.Close()
}
