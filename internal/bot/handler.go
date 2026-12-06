package bot

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	maxbot "github.com/max-messenger/max-bot-api-client-go/v2"
	"github.com/max-messenger/max-bot-api-client-go/v2/model"

	"bot_for_messenger/internal/config"
	"bot_for_messenger/internal/dish"
	"bot_for_messenger/internal/session"
)

type Handler struct {
	api    *maxbot.Api
	store  *session.Store
	dishes *dish.Service
	cfg    config.Config
	logger *slog.Logger
}

type target struct {
	chatID int64
	userID int64
}

func NewHandler(api *maxbot.Api, store *session.Store, dishes *dish.Service, cfg config.Config, logger *slog.Logger) *Handler {
	return &Handler{
		api:    api,
		store:  store,
		dishes: dishes,
		cfg:    cfg,
		logger: logger,
	}
}

func (h *Handler) HandleUpdate(ctx context.Context, update model.Update) {
	t := targetFromUpdate(update)
	userID := userIDFromUpdate(update)
	if userID == 0 {
		h.logger.Warn("update without user id", "type", update.UpdateType)
		return
	}

	switch update.UpdateType {
	case model.UpdateBotStarted:
		h.store.Reset(userID)
		if err := h.sendWelcome(ctx, t); err != nil {
			h.logger.Error("send welcome failed", "error", err)
		}
	case model.UpdateMessageCreated:
		h.handleMessage(ctx, t, userID, update)
	case model.UpdateMessageCallback:
		h.handleCallback(ctx, t, userID, update)
	default:
		h.logger.Debug("ignored update type", "type", update.UpdateType)
	}
}

func (h *Handler) handleMessage(ctx context.Context, t target, userID int64, update model.Update) {
	cmd := update.GetCommand()
	if cmd.Command == "/start" {
		h.store.Reset(userID)
		if err := h.sendWelcome(ctx, t); err != nil {
			h.logger.Error("send welcome failed", "error", err)
		}
		return
	}

	current, ok := h.store.Get(userID)
	if !ok {
		if err := h.send(ctx, t, welcomeText, welcomeKeyboard()); err != nil {
			h.logger.Error("send start offer failed", "error", err)
		}
		return
	}

	if current.Generating {
		_ = h.send(ctx, t, waitText, nil)
		return
	}

	switch current.CurrentStep {
	case session.StepMealType, session.StepCookingTime, session.StepSpicyLevel, session.StepDietType, session.StepCuisineType, session.StepCalorieLevel:
		_ = h.send(ctx, t, pickOneText, questionKeyboard(current.CurrentStep))
	case session.StepDishResults:
		_ = h.send(ctx, t, renderDishes(current.GeneratedDishes), dishesKeyboard(current.GeneratedDishes))
	case session.StepDishRecipe:
		_ = h.send(ctx, t, pickOneText, recipeActionsKeyboard())
	default:
		_ = h.send(ctx, t, welcomeText, welcomeKeyboard())
	}
}

func (h *Handler) handleCallback(ctx context.Context, t target, userID int64, update model.Update) {
	callback := update.GetCallback()
	h.answerCallback(ctx, callback.CallbackID)

	payload := strings.TrimSpace(callback.Payload)
	switch {
	case payload == payloadStartSelection:
		h.store.StartSelection(userID)
		h.sendQuestion(ctx, t, session.StepMealType)
	case payload == payloadRestart:
		h.store.StartSelection(userID)
		h.sendQuestion(ctx, t, session.StepMealType)
	case strings.HasPrefix(payload, "meal:"):
		h.applyMeal(ctx, t, userID, strings.TrimPrefix(payload, "meal:"))
	case strings.HasPrefix(payload, "time:"):
		h.applyCookingTime(ctx, t, userID, strings.TrimPrefix(payload, "time:"))
	case strings.HasPrefix(payload, "spicy:"):
		h.applySpicy(ctx, t, userID, strings.TrimPrefix(payload, "spicy:"))
	case strings.HasPrefix(payload, "diet:"):
		h.applyDiet(ctx, t, userID, strings.TrimPrefix(payload, "diet:"))
	case strings.HasPrefix(payload, "cuisine:"):
		h.applyCuisine(ctx, t, userID, strings.TrimPrefix(payload, "cuisine:"))
	case strings.HasPrefix(payload, "calories:"):
		h.applyCalories(ctx, t, userID, strings.TrimPrefix(payload, "calories:"))
	case payload == payloadMoreDishes:
		h.handleMoreDishes(ctx, t, userID)
	case payload == payloadRetryDishes:
		h.retryDishes(ctx, t, userID)
	case strings.HasPrefix(payload, "dish:"):
		h.handleDishSelection(ctx, t, userID, strings.TrimPrefix(payload, "dish:"))
	case payload == payloadBackToDishes:
		h.handleBackToDishes(ctx, t, userID)
	case payload == payloadRetryRecipe:
		h.retryRecipe(ctx, t, userID)
	default:
		h.sendStale(ctx, t)
	}
}

func (h *Handler) applyMeal(ctx context.Context, t target, userID int64, raw string) {
	value := dish.MealType(raw)
	if !dish.IsMealType(value) {
		h.sendStale(ctx, t)
		return
	}
	h.applyPreference(ctx, t, userID, session.StepMealType, session.StepCookingTime, func(p *dish.Preferences) {
		p.MealType = value
	})
}

func (h *Handler) applyCookingTime(ctx context.Context, t target, userID int64, raw string) {
	value := dish.CookingTime(raw)
	if !dish.IsCookingTime(value) {
		h.sendStale(ctx, t)
		return
	}
	h.applyPreference(ctx, t, userID, session.StepCookingTime, session.StepSpicyLevel, func(p *dish.Preferences) {
		p.CookingTime = value
	})
}

func (h *Handler) applySpicy(ctx context.Context, t target, userID int64, raw string) {
	value := dish.SpicyLevel(raw)
	if !dish.IsSpicyLevel(value) {
		h.sendStale(ctx, t)
		return
	}
	h.applyPreference(ctx, t, userID, session.StepSpicyLevel, session.StepDietType, func(p *dish.Preferences) {
		p.SpicyLevel = value
	})
}

func (h *Handler) applyDiet(ctx context.Context, t target, userID int64, raw string) {
	value := dish.DietType(raw)
	if !dish.IsDietType(value) {
		h.sendStale(ctx, t)
		return
	}
	h.applyPreference(ctx, t, userID, session.StepDietType, session.StepCuisineType, func(p *dish.Preferences) {
		p.DietType = value
	})
}

func (h *Handler) applyCuisine(ctx context.Context, t target, userID int64, raw string) {
	value := dish.CuisineGroup(raw)
	if !dish.IsCuisineGroup(value) {
		h.sendStale(ctx, t)
		return
	}
	h.applyPreference(ctx, t, userID, session.StepCuisineType, session.StepCalorieLevel, func(p *dish.Preferences) {
		p.CuisineType = value
	})
}

func (h *Handler) applyCalories(ctx context.Context, t target, userID int64, raw string) {
	value := dish.CalorieLevel(raw)
	if !dish.IsCalorieLevel(value) {
		h.sendStale(ctx, t)
		return
	}

	applied := false
	current, ok := h.store.Update(userID, func(s *session.UserSession) {
		if s.CurrentStep != session.StepCalorieLevel {
			return
		}
		s.Preferences.CalorieLevel = value
		s.CurrentStep = session.StepDishSearch
		s.GeneratedDishes = nil
		s.SelectedDish = nil
		applied = true
	})
	if !ok || !applied || !current.Preferences.Complete() {
		h.sendStale(ctx, t)
		return
	}

	_ = h.send(ctx, t, searchingText, nil)
	h.generateDishes(ctx, t, userID)
}

func (h *Handler) applyPreference(ctx context.Context, t target, userID int64, expected, next session.Step, apply func(*dish.Preferences)) {
	applied := false
	_, ok := h.store.Update(userID, func(s *session.UserSession) {
		if s.CurrentStep != expected {
			return
		}
		apply(&s.Preferences)
		s.CurrentStep = next
		applied = true
	})
	if !ok || !applied {
		h.sendStale(ctx, t)
		return
	}
	h.sendQuestion(ctx, t, next)
}

func (h *Handler) handleMoreDishes(ctx context.Context, t target, userID int64) {
	current, ok := h.store.Get(userID)
	if !ok || current.CurrentStep != session.StepDishResults || len(current.GeneratedDishes) != 5 {
		h.sendStale(ctx, t)
		return
	}

	h.store.Update(userID, func(s *session.UserSession) {
		s.AddGeneratedToSeen()
		s.CurrentStep = session.StepDishSearch
	})

	_ = h.send(ctx, t, searchingText, nil)
	h.generateDishes(ctx, t, userID)
}

func (h *Handler) retryDishes(ctx context.Context, t target, userID int64) {
	current, ok := h.store.Get(userID)
	if !ok || !current.Preferences.Complete() {
		h.sendStale(ctx, t)
		return
	}
	h.store.Update(userID, func(s *session.UserSession) {
		s.CurrentStep = session.StepDishSearch
	})
	_ = h.send(ctx, t, searchingText, nil)
	h.generateDishes(ctx, t, userID)
}

func (h *Handler) handleDishSelection(ctx context.Context, t target, userID int64, rawIndex string) {
	index, err := strconv.Atoi(rawIndex)
	if err != nil {
		h.sendStale(ctx, t)
		return
	}

	current, ok := h.store.Get(userID)
	if !ok || current.CurrentStep != session.StepDishResults || index < 0 || index >= len(current.GeneratedDishes) {
		h.sendStale(ctx, t)
		return
	}
	if current.Generating {
		return
	}

	selected := current.GeneratedDishes[index]
	cacheKey := dish.NormalizeName(selected.Name)
	if recipe, ok := current.Recipes[cacheKey]; ok {
		h.store.Update(userID, func(s *session.UserSession) {
			s.SelectedDish = &selected
			s.CurrentStep = session.StepDishRecipe
		})
		h.sendRecipe(ctx, t, recipe)
		return
	}

	h.store.Update(userID, func(s *session.UserSession) {
		s.SelectedDish = &selected
		s.CurrentStep = session.StepDishRecipe
	})
	_ = h.send(ctx, t, recipeWait, nil)
	h.generateRecipe(ctx, t, userID, selected)
}

func (h *Handler) handleBackToDishes(ctx context.Context, t target, userID int64) {
	current, ok := h.store.Update(userID, func(s *session.UserSession) {
		if len(s.GeneratedDishes) == 5 {
			s.CurrentStep = session.StepDishResults
		}
	})
	if !ok || len(current.GeneratedDishes) != 5 {
		h.sendStale(ctx, t)
		return
	}
	_ = h.send(ctx, t, renderDishes(current.GeneratedDishes), dishesKeyboard(current.GeneratedDishes))
}

func (h *Handler) retryRecipe(ctx context.Context, t target, userID int64) {
	current, ok := h.store.Get(userID)
	if !ok || current.SelectedDish == nil || !current.Preferences.Complete() {
		h.sendStale(ctx, t)
		return
	}
	if current.Generating {
		return
	}
	_ = h.send(ctx, t, recipeWait, nil)
	h.generateRecipe(ctx, t, userID, *current.SelectedDish)
}

func (h *Handler) generateDishes(ctx context.Context, t target, userID int64) {
	current, ok := h.store.TryBeginGeneration(userID)
	if !ok {
		return
	}

	dishes, err := h.dishes.GenerateDishOptions(ctx, current.Preferences, current.ExcludedDishNames())
	if err != nil {
		h.store.EndGeneration(userID)
		h.logger.Error("dish options failed", "error", err)
		_ = h.send(ctx, t, dishErrorText, dishErrorKeyboard())
		return
	}

	current, ok = h.store.SetDishes(userID, dishes)
	if !ok {
		return
	}
	_ = h.send(ctx, t, renderDishes(current.GeneratedDishes), dishesKeyboard(current.GeneratedDishes))
}

func (h *Handler) generateRecipe(ctx context.Context, t target, userID int64, selected dish.Dish) {
	current, ok := h.store.TryBeginGeneration(userID)
	if !ok {
		return
	}

	recipe, err := h.dishes.GenerateRecipe(ctx, current.Preferences, selected)
	if err != nil {
		h.store.EndGeneration(userID)
		h.logger.Error("recipe failed", "error", err)
		_ = h.send(ctx, t, recipeErrorText, recipeErrorKeyboard())
		return
	}

	_, ok = h.store.SetRecipe(userID, selected, recipe)
	if !ok {
		return
	}
	h.sendRecipe(ctx, t, recipe)
}

func (h *Handler) sendQuestion(ctx context.Context, t target, step session.Step) {
	_ = h.send(ctx, t, questionText(step), questionKeyboard(step))
}

func (h *Handler) sendStale(ctx context.Context, t target) {
	_ = h.send(ctx, t, staleText, restartKeyboard())
}

func (h *Handler) sendWelcome(ctx context.Context, t target) error {
	if err := h.sendWelcomeImage(ctx, t); err != nil {
		h.logger.Warn("welcome image skipped", "error", err)
	}
	return h.send(ctx, t, welcomeText, welcomeKeyboard())
}

func (h *Handler) sendWelcomeImage(ctx context.Context, t target) error {
	if strings.TrimSpace(h.cfg.WelcomeImagePath) == "" {
		return fmt.Errorf("WELCOME_IMAGE_PATH is empty")
	}

	file, err := os.Open(h.cfg.WelcomeImagePath)
	if err != nil {
		return err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}

	token, err := h.api.Upload.Upload(ctx, model.UploadImage, file, info.Name(), info.Size())
	if err != nil {
		return err
	}

	msg := h.newMessage(t).AddAttachByToken(token, model.AttachImage)
	_, err = h.api.Messages.Send(ctx, msg)
	return err
}

func (h *Handler) sendRecipe(ctx context.Context, t target, recipe dish.Recipe) {
	parts := splitMessage(renderRecipe(recipe), maxMessageRunes)
	for i, part := range parts {
		var keyboard *model.Keyboard
		if i == len(parts)-1 {
			keyboard = recipeActionsKeyboard()
		}
		if err := h.send(ctx, t, part, keyboard); err != nil {
			h.logger.Error("send recipe failed", "error", err)
			return
		}
	}
}

func (h *Handler) send(ctx context.Context, t target, text string, keyboard *model.Keyboard) error {
	msg := h.newMessage(t).SetText(text)
	if keyboard != nil {
		msg.AddKeyboard(keyboard)
	}
	_, err := h.api.Messages.Send(ctx, msg)
	if err != nil {
		h.logger.Error("MAX send message failed", "error", err)
	}
	return err
}

func (h *Handler) newMessage(t target) *maxbot.Message {
	msg := maxbot.NewMessage()
	if t.chatID != 0 {
		msg.SetChat(t.chatID)
	}
	if t.userID != 0 {
		msg.SetUser(t.userID)
	}
	return msg
}

func (h *Handler) answerCallback(ctx context.Context, callbackID string) {
	if callbackID == "" {
		return
	}
	if _, err := h.api.Messages.AnswerOnCallback(ctx, callbackID, model.CallbackAnswer{}); err != nil {
		h.logger.Warn("answer callback failed", "error", err)
	}
}

func targetFromUpdate(update model.Update) target {
	userID := userIDFromUpdate(update)
	return target{chatID: update.ChatID, userID: userID}
}

func userIDFromUpdate(update model.Update) int64 {
	if update.Callback != nil && update.Callback.User.UserID > 0 {
		return update.Callback.User.UserID
	}
	if update.UserID > 0 {
		return update.UserID
	}
	if update.User != nil && update.User.UserID > 0 {
		return update.User.UserID
	}
	return 0
}
