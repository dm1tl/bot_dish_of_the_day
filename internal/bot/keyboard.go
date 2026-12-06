package bot

import (
	"fmt"

	"github.com/max-messenger/max-bot-api-client-go/v2/model"

	"bot_for_messenger/internal/dish"
	"bot_for_messenger/internal/session"
)

func welcomeKeyboard() *model.Keyboard {
	keyboard := model.NewKeyboard()
	keyboard.AddRow().AddCallBack("🍽 Начать выбирать блюдо", payloadStartSelection)
	return keyboard
}

func restartKeyboard() *model.Keyboard {
	keyboard := model.NewKeyboard()
	keyboard.AddRow().AddCallBack("🔁 Начать заново", payloadRestart)
	return keyboard
}

func dishErrorKeyboard() *model.Keyboard {
	keyboard := model.NewKeyboard()
	keyboard.AddRow().AddCallBack("🔄 Попробовать снова", payloadRetryDishes)
	keyboard.AddRow().AddCallBack("🔁 Начать заново", payloadRestart)
	return keyboard
}

func recipeErrorKeyboard() *model.Keyboard {
	keyboard := model.NewKeyboard()
	keyboard.AddRow().AddCallBack("🔄 Попробовать снова", payloadRetryRecipe)
	keyboard.AddRow().AddCallBack("⬅️ К другим блюдам", payloadBackToDishes)
	return keyboard
}

func recipeActionsKeyboard() *model.Keyboard {
	keyboard := model.NewKeyboard()
	keyboard.AddRow().AddCallBack("⬅️ К другим блюдам", payloadBackToDishes)
	keyboard.AddRow().AddCallBack("🔁 Новый подбор", payloadRestart)
	return keyboard
}

func dishesKeyboard(dishes []dish.Dish) *model.Keyboard {
	keyboard := model.NewKeyboard()
	for i, item := range dishes {
		keyboard.AddRow().AddCallBack(fmt.Sprintf("%d. %s", i+1, shortenButtonText(item.Name, 52)), fmt.Sprintf("dish:%d", i))
	}
	keyboard.AddRow().AddCallBack("🔄 Другие варианты", payloadMoreDishes)
	keyboard.AddRow().AddCallBack("🔁 Начать заново", payloadRestart)
	return keyboard
}

func questionText(step session.Step) string {
	switch step {
	case session.StepMealType:
		return "Какой приём пищи вас интересует?"
	case session.StepCookingTime:
		return "Сколько времени есть на готовку?"
	case session.StepSpicyLevel:
		return "Как насчёт острого?"
	case session.StepDietType:
		return "Какой вариант вам подходит?"
	case session.StepCuisineType:
		return "Какую кухню хочется сегодня?"
	case session.StepCalorieLevel:
		return "Насколько сытным должно быть блюдо?"
	default:
		return pickOneText
	}
}

func questionKeyboard(step session.Step) *model.Keyboard {
	keyboard := model.NewKeyboard()
	switch step {
	case session.StepMealType:
		keyboard.AddRow().AddCallBack("🌅 Завтрак", "meal:breakfast")
		keyboard.AddRow().AddCallBack("☀️ Обед", "meal:lunch")
		keyboard.AddRow().AddCallBack("🌙 Ужин", "meal:dinner")
	case session.StepCookingTime:
		keyboard.AddRow().AddCallBack("⚡ До 15 минут", "time:up_to_15")
		keyboard.AddRow().AddCallBack("🕐 15–30 минут", "time:15_30")
		keyboard.AddRow().AddCallBack("🍳 30–60 минут", "time:30_60")
		keyboard.AddRow().AddCallBack("🤷 Время неважно", "time:any")
	case session.StepSpicyLevel:
		keyboard.AddRow().AddCallBack("🙂 Без острого", "spicy:none")
		keyboard.AddRow().AddCallBack("🌶 Немного острого", "spicy:mild")
		keyboard.AddRow().AddCallBack("🌶🌶 Можно поострее", "spicy:spicy")
		keyboard.AddRow().AddCallBack("🤷 Неважно", "spicy:any")
	case session.StepDietType:
		keyboard.AddRow().AddCallBack("🍗 Обычное", "diet:regular")
		keyboard.AddRow().AddCallBack("🥬 Вегетарианское", "diet:vegetarian")
		keyboard.AddRow().AddCallBack("🤷 Неважно", "diet:any")
	case session.StepCuisineType:
		keyboard.AddRow().AddCallBack("🏠 Домашняя", "cuisine:home")
		keyboard.AddRow().AddCallBack("🇪🇺 Европейская", "cuisine:european")
		keyboard.AddRow().AddCallBack("🍜 Азиатская", "cuisine:asian")
		keyboard.AddRow().AddCallBack("🌮 Что-нибудь необычное", "cuisine:unusual")
		keyboard.AddRow().AddCallBack("🌍 Неважно", "cuisine:any")
	case session.StepCalorieLevel:
		keyboard.AddRow().AddCallBack("🥗 Лёгкое", "calories:light")
		keyboard.AddRow().AddCallBack("🍽 Среднее", "calories:medium")
		keyboard.AddRow().AddCallBack("🍖 Сытное", "calories:hearty")
		keyboard.AddRow().AddCallBack("🤷 Неважно", "calories:any")
	default:
		return nil
	}
	return keyboard
}

func shortenButtonText(text string, maxRunes int) string {
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	if maxRunes <= 1 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-1]) + "…"
}
