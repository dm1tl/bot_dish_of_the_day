package dish

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

type AIClient interface {
	GenerateDishOptions(ctx context.Context, prefs Preferences, excluded []string, feedback []string, model string) ([]Dish, error)
	GenerateRecipe(ctx context.Context, prefs Preferences, selected Dish, feedback []string, model string) (Recipe, error)
	AuditRecipe(ctx context.Context, prefs Preferences, selected Dish, recipe Recipe, model string) (AuditResult, error)
}

type Service struct {
	ai            AIClient
	model         string
	fallbackModel string
	logger        *slog.Logger
}

func NewService(ai AIClient, model, fallbackModel string, logger *slog.Logger) *Service {
	return &Service{
		ai:            ai,
		model:         model,
		fallbackModel: fallbackModel,
		logger:        logger,
	}
}

func (s *Service) GenerateDishOptions(ctx context.Context, prefs Preferences, excluded []string) ([]Dish, error) {
	if reasons := ValidatePreferences(prefs); len(reasons) > 0 {
		return nil, validationError(reasons)
	}

	models := []generationModel{
		{name: s.model, attempts: 2},
		{name: s.fallbackModel, attempts: 1},
	}

	var lastReasons []string
	for modelIndex, model := range models {
		if modelIndex > 0 {
			s.logger.Warn("switching to fallback model", "operation", "GenerateDishOptions", "model", model.name, "reasons", compactReasons(lastReasons))
		}
		feedback := lastReasons
		for attempt := 1; attempt <= model.attempts; attempt++ {
			dishes, err := s.ai.GenerateDishOptions(ctx, prefs, excluded, feedback, model.name)
			if err != nil {
				lastReasons = []string{safeReason(err)}
				s.logger.Warn("GigaChat dish generation failed", "model", model.name, "attempt", attempt, "error", err)
				feedback = lastReasons
				continue
			}

			reasons := ValidateDishes(dishes, prefs, excluded)
			if len(reasons) == 0 {
				assignDishIDs(dishes)
				return dishes, nil
			}

			lastReasons = reasons
			s.logger.Warn("dish validation failed", "model", model.name, "attempt", attempt, "reasons", compactReasons(reasons))
			feedback = reasons
		}
	}

	return nil, validationError(lastReasons)
}

func (s *Service) GenerateRecipe(ctx context.Context, prefs Preferences, selected Dish) (Recipe, error) {
	if reasons := ValidatePreferences(prefs); len(reasons) > 0 {
		return Recipe{}, validationError(reasons)
	}

	models := []generationModel{
		{name: s.model, attempts: 2},
		{name: s.fallbackModel, attempts: 1},
	}

	var lastReasons []string
	for modelIndex, model := range models {
		if modelIndex > 0 {
			s.logger.Warn("switching to fallback model", "operation", "GenerateRecipe", "model", model.name, "reasons", compactReasons(lastReasons))
		}
		feedback := lastReasons
		for attempt := 1; attempt <= model.attempts; attempt++ {
			recipe, err := s.ai.GenerateRecipe(ctx, prefs, selected, feedback, model.name)
			if err != nil {
				lastReasons = []string{safeReason(err)}
				s.logger.Warn("GigaChat recipe generation failed", "model", model.name, "attempt", attempt, "error", err)
				feedback = lastReasons
				continue
			}

			reasons := ValidateRecipe(recipe, selected, prefs)
			if len(reasons) > 0 {
				lastReasons = reasons
				s.logger.Warn("recipe validation failed", "model", model.name, "attempt", attempt, "reasons", compactReasons(reasons))
				feedback = reasons
				continue
			}

			audit, err := s.ai.AuditRecipe(ctx, prefs, selected, recipe, model.name)
			if err != nil {
				lastReasons = []string{safeReason(err)}
				s.logger.Warn("GigaChat recipe audit failed", "model", model.name, "attempt", attempt, "error", err)
				feedback = lastReasons
				continue
			}
			if auditReasons := ValidateAudit(audit); len(auditReasons) > 0 {
				lastReasons = auditReasons
				s.logger.Warn("recipe audit response validation failed", "model", model.name, "attempt", attempt, "reasons", compactReasons(auditReasons))
				feedback = auditReasons
				continue
			}
			if !audit.Valid {
				lastReasons = audit.Issues
				s.logger.Warn("recipe audit rejected recipe", "model", model.name, "attempt", attempt, "reasons", compactReasons(audit.Issues))
				feedback = audit.Issues
				continue
			}

			return recipe, nil
		}
	}

	return Recipe{}, validationError(lastReasons)
}

type generationModel struct {
	name     string
	attempts int
}

func assignDishIDs(dishes []Dish) {
	for i := range dishes {
		dishes[i].ID = fmt.Sprintf("%d", i)
	}
}

func validationError(reasons []string) error {
	if len(reasons) == 0 {
		return errors.New("validation failed")
	}
	return fmt.Errorf("validation failed: %s", compactReasons(reasons))
}

func safeReason(err error) string {
	if err == nil {
		return "неизвестная ошибка"
	}
	msg := err.Error()
	if len([]rune(msg)) > 160 {
		msg = string([]rune(msg)[:160]) + "..."
	}
	return msg
}

func compactReasons(reasons []string) string {
	if len(reasons) == 0 {
		return ""
	}
	limit := len(reasons)
	if limit > 5 {
		limit = 5
	}
	out := ""
	for i := 0; i < limit; i++ {
		if i > 0 {
			out += "; "
		}
		out += reasons[i]
	}
	if len(reasons) > limit {
		out += "; ..."
	}
	return out
}
