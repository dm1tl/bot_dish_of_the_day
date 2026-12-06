package dish

import (
	"fmt"
	"strings"
	"unicode"
)

const (
	minCaloriesPerServing = 50
	maxCaloriesPerServing = 2000
	maxDishDescriptionLen = 220
	maxRecipeTextLen      = 900
)

func ValidatePreferences(p Preferences) []string {
	var reasons []string
	if !IsMealType(p.MealType) {
		reasons = append(reasons, "неверный приём пищи")
	}
	if !IsCookingTime(p.CookingTime) {
		reasons = append(reasons, "неверное ограничение времени")
	}
	if !IsSpicyLevel(p.SpicyLevel) {
		reasons = append(reasons, "неверный уровень остроты")
	}
	if !IsDietType(p.DietType) {
		reasons = append(reasons, "неверный тип питания")
	}
	if !IsCuisineGroup(p.CuisineType) {
		reasons = append(reasons, "неверная категория кухни")
	}
	if !IsCalorieLevel(p.CalorieLevel) {
		reasons = append(reasons, "неверная категория калорийности")
	}
	return reasons
}

func ValidateDishes(dishes []Dish, prefs Preferences, excluded []string) []string {
	reasons := ValidatePreferences(prefs)
	if len(dishes) != 5 {
		reasons = append(reasons, "нужно ровно 5 блюд")
	}

	excludedSet := make(map[string]struct{}, len(excluded))
	for _, name := range excluded {
		if normalized := NormalizeName(name); normalized != "" {
			excludedSet[normalized] = struct{}{}
		}
	}

	seen := make(map[string]struct{}, len(dishes))
	for i, d := range dishes {
		prefix := fmt.Sprintf("блюдо %d: ", i+1)

		name := strings.TrimSpace(d.Name)
		normalizedName := NormalizeName(name)
		if name == "" {
			reasons = append(reasons, prefix+"пустое название")
		}
		if hasBadControls(name) {
			reasons = append(reasons, prefix+"название содержит управляющие символы")
		}
		if normalizedName != "" {
			if _, ok := seen[normalizedName]; ok {
				reasons = append(reasons, prefix+"название повторяется")
			}
			seen[normalizedName] = struct{}{}
			if _, ok := excludedSet[normalizedName]; ok {
				reasons = append(reasons, prefix+"название уже показывалось")
			}
		}

		if !validPlainField(d.Description, maxDishDescriptionLen) {
			reasons = append(reasons, prefix+"описание пустое, слишком длинное или содержит мусор")
		}
		if !validPlainField(d.Cuisine, 80) {
			reasons = append(reasons, prefix+"кухня пустая или содержит мусор")
		}
		if !IsDishCuisineGroup(d.CuisineGroup) {
			reasons = append(reasons, prefix+"неверная группа кухни")
		}
		if !IsDishSpicyLevel(d.SpicyLevel) {
			reasons = append(reasons, prefix+"неверный уровень остроты")
		}
		reasons = append(reasons, validateCookingTime(d.CookingTimeMinutes, prefs.CookingTime, prefix)...)
		reasons = append(reasons, validateCalories(d.CaloriesPerServing, prefs.CalorieLevel, prefix)...)

		if prefs.SpicyLevel != SpicyAny && d.SpicyLevel != string(prefs.SpicyLevel) {
			reasons = append(reasons, prefix+"острота не соответствует выбору")
		}
		if prefs.DietType == DietVegetarian && !d.Vegetarian {
			reasons = append(reasons, prefix+"блюдо должно быть вегетарианским")
		}
		if prefs.CuisineType != CuisineAny && d.CuisineGroup != string(prefs.CuisineType) {
			reasons = append(reasons, prefix+"группа кухни не соответствует выбору")
		}
	}

	return reasons
}

func ValidateRecipe(recipe Recipe, selected Dish, prefs Preferences) []string {
	reasons := ValidatePreferences(prefs)
	if strings.TrimSpace(recipe.Name) == "" {
		reasons = append(reasons, "пустое название рецепта")
	} else if !recipeNameMatches(recipe.Name, selected.Name) {
		reasons = append(reasons, "название рецепта не соответствует выбранному блюду")
	}
	if hasBadControls(recipe.Name) {
		reasons = append(reasons, "название рецепта содержит управляющие символы")
	}
	if recipe.Servings != 2 {
		reasons = append(reasons, "количество порций должно быть 2")
	}

	reasons = append(reasons, validateCookingTime(recipe.TotalTimeMinutes, prefs.CookingTime, "")...)
	if selected.CookingTimeMinutes > 0 && recipe.TotalTimeMinutes > selected.CookingTimeMinutes+10 {
		reasons = append(reasons, "время рецепта заметно больше заявленного времени блюда")
	}
	reasons = append(reasons, validateCalories(recipe.CaloriesPerServing, prefs.CalorieLevel, "")...)

	if len(recipe.Ingredients) < 3 || len(recipe.Ingredients) > 20 {
		reasons = append(reasons, "ингредиентов должно быть от 3 до 20")
	}
	ingredients := make(map[string]struct{}, len(recipe.Ingredients))
	for i, item := range recipe.Ingredients {
		prefix := fmt.Sprintf("ингредиент %d: ", i+1)
		if !validPlainField(item.Name, 90) {
			reasons = append(reasons, prefix+"название пустое, слишком длинное или содержит мусор")
		}
		if !validPlainField(item.Amount, 60) {
			reasons = append(reasons, prefix+"количество пустое, слишком длинное или содержит мусор")
		}
		normalized := NormalizeName(item.Name)
		if normalized != "" {
			if _, ok := ingredients[normalized]; ok {
				reasons = append(reasons, prefix+"название ингредиента повторяется")
			}
			ingredients[normalized] = struct{}{}
		}
	}

	if len(recipe.Steps) < 3 || len(recipe.Steps) > 12 {
		reasons = append(reasons, "шагов приготовления должно быть от 3 до 12")
	}
	for i, step := range recipe.Steps {
		expected := i + 1
		if step.Number != expected {
			reasons = append(reasons, fmt.Sprintf("шаг %d: номера должны идти подряд с 1", expected))
		}
		if !validPlainField(step.Text, maxRecipeTextLen) {
			reasons = append(reasons, fmt.Sprintf("шаг %d: текст пустой, слишком длинный или содержит мусор", expected))
		}
	}

	return reasons
}

func ValidateAudit(result AuditResult) []string {
	var reasons []string
	if result.Valid && len(result.Issues) != 0 {
		reasons = append(reasons, "валидный audit не должен содержать issues")
	}
	if !result.Valid && len(result.Issues) == 0 {
		reasons = append(reasons, "невалидный audit должен содержать хотя бы одну проблему")
	}
	if len(result.Issues) > 8 {
		reasons = append(reasons, "audit содержит слишком много проблем")
	}
	for i, issue := range result.Issues {
		if !validPlainField(issue, 180) {
			reasons = append(reasons, fmt.Sprintf("audit issue %d пустой, слишком длинный или содержит мусор", i+1))
		}
	}
	return reasons
}

func validateCookingTime(minutes int, limit CookingTime, prefix string) []string {
	if minutes <= 0 || minutes > 240 {
		return []string{prefix + "время приготовления вне разумного диапазона"}
	}
	switch limit {
	case TimeUpTo15:
		if minutes > 15 {
			return []string{prefix + "время должно быть до 15 минут"}
		}
	case Time15To30:
		if minutes < 15 || minutes > 30 {
			return []string{prefix + "время должно быть от 15 до 30 минут"}
		}
	case Time30To60:
		if minutes < 30 || minutes > 60 {
			return []string{prefix + "время должно быть от 30 до 60 минут"}
		}
	case TimeAny:
		return nil
	default:
		return []string{prefix + "неизвестное ограничение времени"}
	}
	return nil
}

func validateCalories(calories int, limit CalorieLevel, prefix string) []string {
	if calories < minCaloriesPerServing || calories > maxCaloriesPerServing {
		return []string{prefix + "калорийность вне разумного диапазона"}
	}
	switch limit {
	case CaloriesLight:
		if calories > 450 {
			return []string{prefix + "калорийность должна быть до 450 ккал"}
		}
	case CaloriesMedium:
		if calories < 450 || calories > 700 {
			return []string{prefix + "калорийность должна быть примерно 450-700 ккал"}
		}
	case CaloriesHearty:
		if calories < 700 {
			return []string{prefix + "калорийность должна быть от 700 ккал"}
		}
	case CaloriesAny:
		return nil
	default:
		return []string{prefix + "неизвестная категория калорийности"}
	}
	return nil
}

func recipeNameMatches(recipeName, selectedName string) bool {
	recipe := NormalizeName(recipeName)
	selected := NormalizeName(selectedName)
	if recipe == "" || selected == "" {
		return false
	}
	return recipe == selected || strings.Contains(recipe, selected) || strings.Contains(selected, recipe)
}

func validPlainField(value string, maxRunes int) bool {
	value = strings.TrimSpace(value)
	if value == "" || len([]rune(value)) > maxRunes {
		return false
	}
	return !hasBadControls(value)
}

func hasBadControls(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return true
		}
	}
	return false
}
