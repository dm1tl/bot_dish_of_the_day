package gigachat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	sdk "github.com/tigusigalpa/gigachat-go"

	"bot_for_messenger/internal/config"
	"bot_for_messenger/internal/dish"
)

type Client struct {
	sdk    *sdk.Client
	sem    chan struct{}
	logger *slog.Logger
}

func NewClient(cfg config.Config, logger *slog.Logger) *Client {
	chatHTTPClient := &http.Client{
		Timeout:   90 * time.Second,
		Transport: newCompatTransport(http.DefaultTransport),
	}

	tokenManager := sdk.NewTokenManager(
		cfg.GigaChatAuthKey,
		sdk.WithScope(cfg.GigaChatScope),
	)

	client := sdk.NewClient(
		tokenManager,
		sdk.WithBaseURI(cfg.GigaChatBaseURI),
		sdk.WithHTTPClient(chatHTTPClient),
		sdk.WithDefaultModel(cfg.GigaChatModel),
	)

	return &Client{
		sdk:    client,
		sem:    make(chan struct{}, 1),
		logger: logger,
	}
}

func (c *Client) GenerateDishOptions(ctx context.Context, prefs dish.Preferences, excluded []string, feedback []string, model string) ([]dish.Dish, error) {
	content, err := c.chat(ctx, []sdk.Message{
		{Role: "system", Content: dishSelectionSystemPrompt},
		{Role: "user", Content: buildDishSelectionUserPrompt(prefs, excluded, feedback)},
	}, model, 0.25, 1200)
	if err != nil {
		return nil, err
	}

	var parsed dish.DishOptionsResponse
	if err := parseStrictJSON(content, &parsed); err != nil {
		return nil, err
	}
	return parsed.Dishes, nil
}

func (c *Client) GenerateRecipe(ctx context.Context, prefs dish.Preferences, selected dish.Dish, feedback []string, model string) (dish.Recipe, error) {
	content, err := c.chat(ctx, []sdk.Message{
		{Role: "system", Content: recipeSystemPrompt},
		{Role: "user", Content: buildRecipeUserPrompt(prefs, selected, feedback)},
	}, model, 0.2, 2500)
	if err != nil {
		return dish.Recipe{}, err
	}

	var parsed dish.Recipe
	if err := parseStrictJSON(content, &parsed); err != nil {
		return dish.Recipe{}, err
	}
	return parsed, nil
}

func (c *Client) AuditRecipe(ctx context.Context, prefs dish.Preferences, selected dish.Dish, recipe dish.Recipe, model string) (dish.AuditResult, error) {
	userPrompt, err := buildAuditUserPrompt(prefs, selected, recipe)
	if err != nil {
		return dish.AuditResult{}, err
	}

	content, err := c.chat(ctx, []sdk.Message{
		{Role: "system", Content: recipeAuditSystemPrompt},
		{Role: "user", Content: userPrompt},
	}, model, 0, 500)
	if err != nil {
		return dish.AuditResult{}, err
	}

	var parsed dish.AuditResult
	if err := parseStrictJSON(content, &parsed); err != nil {
		return dish.AuditResult{}, err
	}
	return parsed, nil
}

func (c *Client) chat(ctx context.Context, messages []sdk.Message, model string, temperature float64, maxTokens int) (string, error) {
	if strings.TrimSpace(model) == "" {
		return "", errors.New("GigaChat model is empty")
	}
	if err := c.acquire(ctx); err != nil {
		return "", err
	}
	defer c.release()

	if err := ctx.Err(); err != nil {
		return "", err
	}

	response, err := c.sdk.Chat(
		messages,
		sdk.WithModel(model),
		sdk.WithTemperature(temperature),
		sdk.WithMaxTokens(maxTokens),
	)
	if err != nil {
		return "", err
	}

	content := strings.TrimSpace(sdk.ExtractContent(response))
	if content == "" {
		return "", fmt.Errorf("GigaChat returned an empty response")
	}
	return content, nil
}

func (c *Client) acquire(ctx context.Context) error {
	select {
	case c.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *Client) release() {
	select {
	case <-c.sem:
	default:
	}
}
