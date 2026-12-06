package session

import "bot_for_messenger/internal/dish"

type Step string

const (
	StepWelcome      Step = "WELCOME"
	StepMealType     Step = "MEAL_TYPE"
	StepCookingTime  Step = "COOKING_TIME"
	StepSpicyLevel   Step = "SPICY_LEVEL"
	StepDietType     Step = "DIET_TYPE"
	StepCuisineType  Step = "CUISINE_TYPE"
	StepCalorieLevel Step = "CALORIE_LEVEL"
	StepDishSearch   Step = "DISH_SEARCH"
	StepDishResults  Step = "DISH_RESULTS"
	StepDishRecipe   Step = "DISH_RECIPE"
)

type UserSession struct {
	CurrentStep     Step
	Preferences     dish.Preferences
	GeneratedDishes []dish.Dish
	SeenDishNames   map[string]struct{}
	SelectedDish    *dish.Dish
	Recipes         map[string]dish.Recipe
	Generating      bool
}

func NewUserSession(step Step) *UserSession {
	return &UserSession{
		CurrentStep:   step,
		SeenDishNames: make(map[string]struct{}),
		Recipes:       make(map[string]dish.Recipe),
	}
}

func (s *UserSession) Clone() *UserSession {
	if s == nil {
		return nil
	}
	clone := *s
	clone.GeneratedDishes = append([]dish.Dish(nil), s.GeneratedDishes...)
	clone.SeenDishNames = make(map[string]struct{}, len(s.SeenDishNames))
	for name := range s.SeenDishNames {
		clone.SeenDishNames[name] = struct{}{}
	}
	clone.Recipes = make(map[string]dish.Recipe, len(s.Recipes))
	for key, recipe := range s.Recipes {
		clone.Recipes[key] = recipe
	}
	if s.SelectedDish != nil {
		selected := *s.SelectedDish
		clone.SelectedDish = &selected
	}
	return &clone
}

func (s *UserSession) ExcludedDishNames() []string {
	if s == nil {
		return nil
	}
	names := make([]string, 0, len(s.SeenDishNames)+len(s.GeneratedDishes))
	seen := make(map[string]struct{}, len(s.SeenDishNames)+len(s.GeneratedDishes))
	for name := range s.SeenDishNames {
		if name != "" {
			names = append(names, name)
			seen[dish.NormalizeName(name)] = struct{}{}
		}
	}
	for _, d := range s.GeneratedDishes {
		normalized := dish.NormalizeName(d.Name)
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		names = append(names, d.Name)
		seen[normalized] = struct{}{}
	}
	return names
}

func (s *UserSession) AddGeneratedToSeen() {
	if s == nil {
		return
	}
	if s.SeenDishNames == nil {
		s.SeenDishNames = make(map[string]struct{})
	}
	for _, d := range s.GeneratedDishes {
		if name := dish.NormalizeName(d.Name); name != "" {
			s.SeenDishNames[name] = struct{}{}
		}
	}
}
