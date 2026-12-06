package dish

import "strings"

type MealType string
type CookingTime string
type SpicyLevel string
type DietType string
type CuisineGroup string
type CalorieLevel string

const (
	MealBreakfast MealType = "breakfast"
	MealLunch     MealType = "lunch"
	MealDinner    MealType = "dinner"

	TimeUpTo15 CookingTime = "up_to_15"
	Time15To30 CookingTime = "15_30"
	Time30To60 CookingTime = "30_60"
	TimeAny    CookingTime = "any"

	SpicyNone SpicyLevel = "none"
	SpicyMild SpicyLevel = "mild"
	SpicyHot  SpicyLevel = "spicy"
	SpicyAny  SpicyLevel = "any"

	DietRegular    DietType = "regular"
	DietVegetarian DietType = "vegetarian"
	DietAny        DietType = "any"

	CuisineHome     CuisineGroup = "home"
	CuisineEuropean CuisineGroup = "european"
	CuisineAsian    CuisineGroup = "asian"
	CuisineUnusual  CuisineGroup = "unusual"
	CuisineAny      CuisineGroup = "any"

	CaloriesLight  CalorieLevel = "light"
	CaloriesMedium CalorieLevel = "medium"
	CaloriesHearty CalorieLevel = "hearty"
	CaloriesAny    CalorieLevel = "any"
)

type Preferences struct {
	MealType     MealType
	CookingTime  CookingTime
	SpicyLevel   SpicyLevel
	DietType     DietType
	CuisineType  CuisineGroup
	CalorieLevel CalorieLevel
}

func (p Preferences) Complete() bool {
	return IsMealType(p.MealType) &&
		IsCookingTime(p.CookingTime) &&
		IsSpicyLevel(p.SpicyLevel) &&
		IsDietType(p.DietType) &&
		IsCuisineGroup(p.CuisineType) &&
		IsCalorieLevel(p.CalorieLevel)
}

type Dish struct {
	ID                 string `json:"-"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	Cuisine            string `json:"cuisine"`
	CuisineGroup       string `json:"cuisine_group"`
	CookingTimeMinutes int    `json:"cooking_time_minutes"`
	CaloriesPerServing int    `json:"calories_per_serving"`
	SpicyLevel         string `json:"spicy_level"`
	Vegetarian         bool   `json:"vegetarian"`
}

type DishOptionsResponse struct {
	Dishes []Dish `json:"dishes"`
}

type Recipe struct {
	Name               string       `json:"name"`
	Servings           int          `json:"servings"`
	TotalTimeMinutes   int          `json:"total_time_minutes"`
	CaloriesPerServing int          `json:"calories_per_serving"`
	Ingredients        []Ingredient `json:"ingredients"`
	Steps              []RecipeStep `json:"steps"`
}

type Ingredient struct {
	Name   string `json:"name"`
	Amount string `json:"amount"`
}

type RecipeStep struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}

type AuditResult struct {
	Valid  bool     `json:"valid"`
	Issues []string `json:"issues"`
}

func NormalizeName(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(name)), " "))
}

func IsMealType(value MealType) bool {
	switch value {
	case MealBreakfast, MealLunch, MealDinner:
		return true
	default:
		return false
	}
}

func IsCookingTime(value CookingTime) bool {
	switch value {
	case TimeUpTo15, Time15To30, Time30To60, TimeAny:
		return true
	default:
		return false
	}
}

func IsSpicyLevel(value SpicyLevel) bool {
	switch value {
	case SpicyNone, SpicyMild, SpicyHot, SpicyAny:
		return true
	default:
		return false
	}
}

func IsDishSpicyLevel(value string) bool {
	switch SpicyLevel(value) {
	case SpicyNone, SpicyMild, SpicyHot:
		return true
	default:
		return false
	}
}

func IsDietType(value DietType) bool {
	switch value {
	case DietRegular, DietVegetarian, DietAny:
		return true
	default:
		return false
	}
}

func IsCuisineGroup(value CuisineGroup) bool {
	switch value {
	case CuisineHome, CuisineEuropean, CuisineAsian, CuisineUnusual, CuisineAny:
		return true
	default:
		return false
	}
}

func IsDishCuisineGroup(value string) bool {
	switch CuisineGroup(value) {
	case CuisineHome, CuisineEuropean, CuisineAsian, CuisineUnusual:
		return true
	default:
		return false
	}
}

func IsCalorieLevel(value CalorieLevel) bool {
	switch value {
	case CaloriesLight, CaloriesMedium, CaloriesHearty, CaloriesAny:
		return true
	default:
		return false
	}
}
