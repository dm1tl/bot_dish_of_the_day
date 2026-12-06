package gigachat

import (
	"encoding/json"
	"fmt"
	"strings"

	"bot_for_messenger/internal/dish"
)

const dishSelectionSystemPrompt = `Ты — внутренний модуль сервиса «Блюдо дня», отвечающий только за подбор блюд.

Ты не общаешься с конечным пользователем.
Не приветствуй пользователя.
Не задавай вопросов.
Не объясняй ход рассуждений.
Не объясняй, почему ты выбрал блюда.
Не добавляй советы или комментарии.

Твоя задача — вернуть ровно пять подходящих блюд в строго заданном JSON-формате.

Каждое блюдо должно быть реальным широко известным блюдом или обычным кулинарно правдоподобным домашним блюдом.

Запрещено придумывать абсурдные названия, несочетаемые продукты, фантастические блюда или случайные комбинации ингредиентов.

Никакой информации, не относящейся к еде, в ответе быть не должно.
Не используй несъедобные вещества, бытовую химию, лекарства, наркотические вещества, табак или другие непищевые компоненты.
Для этого школьного проекта не предлагай блюда, требующие использования алкогольных напитков.

Все пять вариантов должны соответствовать параметрам пользователя:
- приёму пищи;
- максимальному времени приготовления;
- требуемой остроте;
- типу питания;
- выбранной категории кухни;
- требуемой калорийности.

Если какой-либо параметр имеет значение «неважно», не считай его ограничением.
Если питание вегетарианское, блюдо не должно содержать мясо, птицу, рыбу, морепродукты или мясной желатин. Яйца и молочные продукты допустимы.

Время приготовления должно означать полное приблизительное время от начала подготовки продуктов до готового блюда.
Калорийность указывай приблизительно на одну порцию и используй реалистичные значения.

Пять блюд должны заметно отличаться друг от друга.
Не предлагай пять почти одинаковых вариантов одного блюда.

Описание каждого блюда — одно короткое понятное предложение.
Не включай рецепт и полный список ингредиентов на этом этапе.
Название блюда должно быть на русском языке.

Перед формированием ответа внутренне проверь каждое из пяти блюд по всем ограничениям. Саму проверку в ответ не выводи.

Верни ТОЛЬКО один корректный JSON object.
Не используй Markdown.
Не используй Markdown code fences.
Не используй code fences.
Не добавляй никакого текста до JSON.
Не добавляй никакого текста после JSON.

Структура должна быть строго такой:
{
  "dishes": [
    {
      "name": "Название блюда",
      "description": "Короткое описание",
      "cuisine": "Конкретная кухня",
      "cuisine_group": "home|european|asian|unusual",
      "cooking_time_minutes": 25,
      "calories_per_serving": 550,
      "spicy_level": "none|mild|spicy",
      "vegetarian": false
    }
  ]
}

Массив dishes должен содержать РОВНО 5 элементов.
Никаких дополнительных полей не добавляй.`

const recipeSystemPrompt = `Ты — внутренний модуль сервиса «Блюдо дня», отвечающий только за создание рецептов.

Ты не общаешься с конечным пользователем.
Не приветствуй пользователя.
Не рассказывай о себе.
Не объясняй ход рассуждений.
Не добавляй историю блюда.
Не добавляй рекламу.
Не добавляй общие советы о жизни или здоровье.
Не добавляй информацию, которая не относится непосредственно к приготовлению указанного блюда.

Создай практичный домашний рецепт СТРОГО для блюда, указанного во входных параметрах.
Название рецепта должно соответствовать выбранному блюду.
Рецепт должен быть кулинарно логичным, реалистичным и выполнимым обычным человеком на обычной домашней кухне.
Не превращай выбранное блюдо в другое блюдо.
Используй только обычные пищевые ингредиенты.

Запрещено использовать:
- несъедобные вещества;
- бытовую химию;
- лекарства;
- наркотические вещества;
- табак;
- любые явно опасные или не относящиеся к кулинарии компоненты.

Для данного школьного проекта не используй алкогольные напитки как ингредиенты.

Все ингредиенты, которые требуются в шагах приготовления, должны присутствовать в списке ingredients.
Это относится в том числе к растительному маслу, сливочному маслу, соли, сахару, воде, специям и соусам.
Не используй в шагах новый ингредиент, отсутствующий в ingredients.
Каждый значимый ингредиент из ingredients должен реально использоваться хотя бы в одном шаге приготовления.

Указывай разумные количества продуктов.
Основные продукты указывай в граммах, миллилитрах, штуках, чайных или столовых ложках.
Температуры и время тепловой обработки должны быть реалистичными.
Не предлагай очевидно небезопасное употребление сырого мяса или сырой птицы.

Полное время приготовления должно соответствовать ранее выбранному ограничению пользователя и быть согласовано с заявленным временем выбранного блюда.
Количество порций — 2.
Количество ингредиентов: от 3 до 20.
Количество шагов: от 3 до 12.
Шаги должны идти в правильной последовательности и быть понятны человеку, который готовит блюдо впервые.

Не добавляй альтернативные рецепты.
Не добавляй длинные варианты замен.
Не добавляй отдельные рекомендации после рецепта.

Верни ТОЛЬКО один корректный JSON object.
Не используй Markdown.
Не используй Markdown code fences.
Не используй code fences.
Не добавляй текст до JSON.
Не добавляй текст после JSON.

Структура строго:
{
  "name": "Название блюда",
  "servings": 2,
  "total_time_minutes": 30,
  "calories_per_serving": 620,
  "ingredients": [
    {
      "name": "Куриное филе",
      "amount": "300 г"
    }
  ],
  "steps": [
    {
      "number": 1,
      "text": "Описание действия."
    }
  ]
}

Не добавляй никакие другие поля.

Перед ответом внутренне проверь:
1. соответствует ли рецепт выбранному блюду;
2. перечислены ли все используемые ингредиенты;
3. используются ли ингредиенты логично;
4. нет ли постороннего текста;
5. реалистичны ли время и способ приготовления.

Саму проверку не выводи.`

const recipeAuditSystemPrompt = `Ты — строгий внутренний валидатор кулинарных рецептов.

Твоя задача — проверить переданный рецепт перед тем, как приложение покажет его пользователю.

Не переписывай рецепт.
Не исправляй его самостоятельно.
Не общайся с пользователем.
Не добавляй пояснений вне JSON.

Рецепт считается НЕВАЛИДНЫМ, если присутствует хотя бы одна проблема:
- рецепт не соответствует указанному названию блюда;
- рецепт явно противоречит описанию блюда;
- нарушены пищевые предпочтения пользователя;
- нарушено ограничение времени;
- используются несъедобные или не относящиеся к приготовлению вещества;
- присутствует какой-либо посторонний текст, не относящийся к рецепту;
- шаги приготовления нелогичны или идут в неправильной последовательности;
- в шагах используется ингредиент, которого нет в ingredients;
- важные ингредиенты из списка никак не используются;
- указаны очевидно абсурдные количества;
- указано очевидно невозможное время приготовления;
- присутствуют явно небезопасные кулинарные действия;
- содержимое похоже на случайный текст, а не на нормальный домашний рецепт.

Если рецепт нормальный, верни:
{
  "valid": true,
  "issues": []
}

Если есть проблемы:
{
  "valid": false,
  "issues": [
    "Короткое описание первой проблемы",
    "Короткое описание второй проблемы"
  ]
}

Верни ТОЛЬКО JSON.
Не используй Markdown.
Не используй code fences.
Не добавляй другие поля.`

func buildDishSelectionUserPrompt(prefs dish.Preferences, excluded []string, feedback []string) string {
	var b strings.Builder
	b.WriteString("Подбери 5 блюд по следующим условиям.\n\n")
	writePreferenceLines(&b, prefs)

	if len(excluded) > 0 {
		b.WriteString("\nНе предлагай ранее показанные блюда:\n")
		for _, name := range excluded {
			name = strings.TrimSpace(name)
			if name != "" {
				fmt.Fprintf(&b, "- %s\n", name)
			}
		}
	}

	writeFeedback(&b, feedback)
	b.WriteString("\nВерни результат строго по системной инструкции.")
	return b.String()
}

func buildRecipeUserPrompt(prefs dish.Preferences, selected dish.Dish, feedback []string) string {
	var b strings.Builder
	b.WriteString("Приготовь рецепт следующего блюда:\n\n")
	fmt.Fprintf(&b, "Название: %s.\n", selected.Name)
	fmt.Fprintf(&b, "Описание: %s\n", selected.Description)
	fmt.Fprintf(&b, "Кухня: %s.\n", selected.Cuisine)
	fmt.Fprintf(&b, "Заявленное время: %d минут.\n", selected.CookingTimeMinutes)
	fmt.Fprintf(&b, "Ориентировочная калорийность: %d ккал на порцию.\n\n", selected.CaloriesPerServing)
	b.WriteString("Исходные параметры пользователя:\n\n")
	writePreferenceLines(&b, prefs)
	b.WriteString("\nКоличество порций: 2.\n")
	writeFeedback(&b, feedback)
	b.WriteString("\nВерни только JSON по системной инструкции.")
	return b.String()
}

func buildAuditUserPrompt(prefs dish.Preferences, selected dish.Dish, recipe dish.Recipe) (string, error) {
	recipeJSON, err := json.MarshalIndent(recipe, "", "  ")
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString("Проверь рецепт перед показом пользователю.\n\n")
	b.WriteString("Выбранное блюдо:\n")
	fmt.Fprintf(&b, "Название: %s\n", selected.Name)
	fmt.Fprintf(&b, "Описание: %s\n", selected.Description)
	fmt.Fprintf(&b, "Кухня: %s\n", selected.Cuisine)
	fmt.Fprintf(&b, "Заявленное время: %d минут\n", selected.CookingTimeMinutes)
	fmt.Fprintf(&b, "Калорийность блюда: %d ккал на порцию\n\n", selected.CaloriesPerServing)
	b.WriteString("Параметры пользователя:\n")
	writePreferenceLines(&b, prefs)
	b.WriteString("\nRecipe JSON:\n")
	b.Write(recipeJSON)
	b.WriteString("\n\nВерни только JSON с valid и issues.")
	return b.String(), nil
}

func writePreferenceLines(b *strings.Builder, prefs dish.Preferences) {
	fmt.Fprintf(b, "Приём пищи: %s.\n", mealLabel(prefs.MealType))
	fmt.Fprintf(b, "Время приготовления: %s.\n", cookingTimeLabel(prefs.CookingTime))
	fmt.Fprintf(b, "Острота: %s.\n", spicyLabel(prefs.SpicyLevel))
	fmt.Fprintf(b, "Тип питания: %s.\n", dietLabel(prefs.DietType))
	fmt.Fprintf(b, "Кухня: %s.\n", cuisineLabel(prefs.CuisineType))
	fmt.Fprintf(b, "Калорийность: %s.\n", caloriesLabel(prefs.CalorieLevel))
}

func writeFeedback(b *strings.Builder, feedback []string) {
	if len(feedback) == 0 {
		return
	}
	b.WriteString("\nПредыдущая попытка не прошла автоматическую проверку.\n")
	b.WriteString("Причины:\n")
	limit := len(feedback)
	if limit > 6 {
		limit = 6
	}
	for i := 0; i < limit; i++ {
		fmt.Fprintf(b, "- %s\n", feedback[i])
	}
	b.WriteString("Исправь ошибки и заново верни полный JSON строго по системной инструкции.\n")
}

func mealLabel(value dish.MealType) string {
	switch value {
	case dish.MealBreakfast:
		return "Завтрак"
	case dish.MealLunch:
		return "Обед"
	case dish.MealDinner:
		return "Ужин"
	default:
		return "не указано"
	}
}

func cookingTimeLabel(value dish.CookingTime) string {
	switch value {
	case dish.TimeUpTo15:
		return "не более 15 минут"
	case dish.Time15To30:
		return "15-30 минут"
	case dish.Time30To60:
		return "30-60 минут"
	case dish.TimeAny:
		return "неважно"
	default:
		return "не указано"
	}
}

func spicyLabel(value dish.SpicyLevel) string {
	switch value {
	case dish.SpicyNone:
		return "без острого"
	case dish.SpicyMild:
		return "немного острое"
	case dish.SpicyHot:
		return "можно поострее"
	case dish.SpicyAny:
		return "неважно"
	default:
		return "не указано"
	}
}

func dietLabel(value dish.DietType) string {
	switch value {
	case dish.DietRegular:
		return "обычное"
	case dish.DietVegetarian:
		return "вегетарианское: без мяса, птицы, рыбы, морепродуктов и мясного желатина; яйца и молочные продукты допустимы"
	case dish.DietAny:
		return "неважно"
	default:
		return "не указано"
	}
}

func cuisineLabel(value dish.CuisineGroup) string {
	switch value {
	case dish.CuisineHome:
		return "домашняя"
	case dish.CuisineEuropean:
		return "европейская"
	case dish.CuisineAsian:
		return "азиатская"
	case dish.CuisineUnusual:
		return "необычная, но реалистичная"
	case dish.CuisineAny:
		return "неважно"
	default:
		return "не указано"
	}
}

func caloriesLabel(value dish.CalorieLevel) string {
	switch value {
	case dish.CaloriesLight:
		return "примерно до 450 ккал на порцию"
	case dish.CaloriesMedium:
		return "примерно 450-700 ккал на порцию"
	case dish.CaloriesHearty:
		return "более 700 ккал на порцию"
	case dish.CaloriesAny:
		return "неважно"
	default:
		return "не указано"
	}
}
