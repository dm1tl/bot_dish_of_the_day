package app

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	maxbot "github.com/max-messenger/max-bot-api-client-go/v2"

	botapp "bot_for_messenger/internal/bot"
	"bot_for_messenger/internal/config"
	"bot_for_messenger/internal/dish"
	appgiga "bot_for_messenger/internal/gigachat"
	"bot_for_messenger/internal/session"
)

func Run() error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger.Info("starting bot", "config", cfg.String())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	api, err := maxbot.NewApi(
		cfg.MaxBotToken,
		maxbot.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
	)
	if err != nil {
		return err
	}

	info, err := api.Bots.GetMyInfo(ctx)
	if err != nil {
		return err
	}
	logger.Info("connected to MAX", "bot", info.FirstName, "username", info.Username, "bot_id", info.UserID)

	gigaClient := appgiga.NewClient(cfg, logger)
	dishService := dish.NewService(gigaClient, cfg.GigaChatModel, cfg.GigaChatFallbackModel, logger)
	handler := botapp.NewHandler(api, session.NewStore(), dishService, cfg, logger)

	var wg sync.WaitGroup
	defer wg.Wait()

	var marker int64
	for {
		select {
		case <-ctx.Done():
			logger.Info("bot shutdown requested")
			return nil
		default:
		}

		updates, nextMarker, err := api.Subscriptions.GetUpdates(ctx, marker)
		if err != nil {
			if ctx.Err() != nil {
				logger.Info("bot shutdown requested")
				return nil
			}
			logger.Error("MAX updates error", "error", err)
			time.Sleep(2 * time.Second)
			continue
		}
		marker = nextMarker

		for _, update := range updates {
			update := update
			wg.Add(1)
			go func() {
				defer wg.Done()
				handler.HandleUpdate(ctx, update)
			}()
		}
	}
}
