package bot

const (
	payloadStartSelection = "start_selection"
	payloadMoreDishes     = "more_dishes"
	payloadRestart        = "restart"
	payloadBackToDishes   = "back_to_dishes"
	payloadRetryDishes    = "retry_dishes"
	payloadRetryRecipe    = "retry_recipe"

	maxMessageRunes = 4000
)

const welcomeText = `🍽 Блюдо дня

Не знаете, что приготовить сегодня?

Ответьте на несколько коротких вопросов — и найдём пять подходящих вариантов.`

const (
	searchingText = "🔎 Ищем подходящие варианты…"
	recipeWait    = "📖 Готовим рецепт…"
	staleText     = "Этот выбор уже неактуален. Начнём заново?"
	pickOneText   = "Выберите один из вариантов ниже 👇"
	waitText      = "Подбор уже запущен. Пожалуйста, подождите немного."
)

const dishErrorText = `Не получилось подобрать блюда.

Попробуем ещё раз?`

const recipeErrorText = `Не получилось подготовить рецепт.

Попробуем ещё раз?`
