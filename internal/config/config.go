package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
)

const (
	DefaultGigaChatScope         = "GIGACHAT_API_PERS"
	DefaultGigaChatModel         = "GigaChat-3-Ultra"
	DefaultGigaChatFallbackModel = "GigaChat-2-Max"
	DefaultGigaChatBaseURI       = "https://api.giga.chat"
)

// Значения можно передать при сборке через -ldflags="-X ...".
var (
	buildMaxBotToken           string
	buildGigaChatAuthKey       string
	buildGigaChatClientID      string
	buildGigaChatClientSecret  string
	buildGigaChatScope         string
	buildGigaChatModel         string
	buildGigaChatFallbackModel string
	buildGigaChatBaseURI       string
	buildWelcomeImagePath      string
)

type Config struct {
	MaxBotToken           string
	GigaChatAuthKey       string
	GigaChatScope         string
	GigaChatModel         string
	GigaChatFallbackModel string
	GigaChatBaseURI       string
	WelcomeImagePath      string
}

func Load() (Config, error) {
	cfg := Config{
		MaxBotToken: envOrBuild(
			"MAX_BOT_TOKEN",
			buildMaxBotToken,
		),
		GigaChatAuthKey: envOrBuild(
			"GIGACHAT_AUTH_KEY",
			buildGigaChatAuthKey,
		),
		GigaChatScope: envOrDefault(
			"GIGACHAT_SCOPE",
			buildOrDefault(buildGigaChatScope, DefaultGigaChatScope),
		),
		GigaChatModel: envOrDefault(
			"GIGACHAT_MODEL",
			buildOrDefault(buildGigaChatModel, DefaultGigaChatModel),
		),
		GigaChatFallbackModel: envOrDefault(
			"GIGACHAT_FALLBACK_MODEL",
			buildOrDefault(buildGigaChatFallbackModel, DefaultGigaChatFallbackModel),
		),
		GigaChatBaseURI: envOrDefault(
			"GIGACHAT_BASE_URI",
			buildOrDefault(buildGigaChatBaseURI, DefaultGigaChatBaseURI),
		),
		WelcomeImagePath: envOrBuild(
			"WELCOME_IMAGE_PATH",
			buildWelcomeImagePath,
		),
	}

	if cfg.MaxBotToken == "" {
		return Config{}, errors.New("MAX_BOT_TOKEN is required")
	}

	if cfg.GigaChatAuthKey == "" {
		clientID := envOrBuild(
			"GIGACHAT_CLIENT_ID",
			buildGigaChatClientID,
		)
		clientSecret := envOrBuild(
			"GIGACHAT_CLIENT_SECRET",
			buildGigaChatClientSecret,
		)

		if clientID != "" && clientSecret != "" {
			cfg.GigaChatAuthKey = base64.StdEncoding.EncodeToString(
				[]byte(clientID + ":" + clientSecret),
			)
		}
	}

	if cfg.GigaChatAuthKey == "" {
		return Config{}, errors.New(
			"GIGACHAT_AUTH_KEY or GIGACHAT_CLIENT_ID/GIGACHAT_CLIENT_SECRET is required",
		)
	}

	if cfg.GigaChatModel == "" {
		return Config{}, errors.New("GIGACHAT_MODEL is required")
	}

	if cfg.GigaChatFallbackModel == "" {
		return Config{}, errors.New("GIGACHAT_FALLBACK_MODEL is required")
	}

	if cfg.GigaChatBaseURI == "" {
		return Config{}, errors.New("GIGACHAT_BASE_URI is required")
	}

	return cfg, nil
}

func (c Config) String() string {
	return fmt.Sprintf(
		"model=%s fallback_model=%s base_uri=%s welcome_image_configured=%t",
		c.GigaChatModel,
		c.GigaChatFallbackModel,
		c.GigaChatBaseURI,
		c.WelcomeImagePath != "",
	)
}

func envOrBuild(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return strings.TrimSpace(fallback)
}

func buildOrDefault(value, fallback string) string {
	if value := strings.TrimSpace(value); value != "" {
		return value
	}
	return fallback
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
