package bot

import (
	"fmt"
	"strings"

	"bot_for_messenger/internal/dish"
)

func renderDishes(dishes []dish.Dish) string {
	var b strings.Builder
	b.WriteString("Вот что можно приготовить сегодня 👇\n")
	for i, item := range dishes {
		fmt.Fprintf(&b, "\n%d. %s\n", i+1, cleanLine(item.Name))
		fmt.Fprintf(&b, "%s\n", cleanLine(item.Description))
		fmt.Fprintf(&b, "⏱ %d минут\n", item.CookingTimeMinutes)
		fmt.Fprintf(&b, "🔥 около %d ккал\n", item.CaloriesPerServing)
		fmt.Fprintf(&b, "🌏 %s\n", cleanLine(item.Cuisine))
		fmt.Fprintf(&b, "%s\n", dishSpicyLabel(item.SpicyLevel))
	}
	return b.String()
}

func renderRecipe(recipe dish.Recipe) string {
	var b strings.Builder
	fmt.Fprintf(&b, "🍽 %s\n\n", cleanLine(recipe.Name))
	fmt.Fprintf(&b, "⏱ %d минут\n", recipe.TotalTimeMinutes)
	fmt.Fprintf(&b, "🍽 %d порции\n", recipe.Servings)
	fmt.Fprintf(&b, "🔥 около %d ккал\n\n", recipe.CaloriesPerServing)

	b.WriteString("🛒 Ингредиенты\n\n")
	for _, item := range recipe.Ingredients {
		fmt.Fprintf(&b, "• %s — %s\n", cleanLine(item.Name), cleanLine(item.Amount))
	}

	b.WriteString("\n👨‍🍳 Приготовление\n\n")
	for _, step := range recipe.Steps {
		fmt.Fprintf(&b, "%d. %s\n\n", step.Number, cleanLine(step.Text))
	}
	b.WriteString("Приятного аппетита! 🍽")
	return b.String()
}

func splitMessage(text string, maxRunes int) []string {
	if len([]rune(text)) <= maxRunes {
		return []string{text}
	}

	paragraphs := strings.Split(text, "\n\n")
	parts := make([]string, 0, 2)
	var current strings.Builder

	flush := func() {
		if current.Len() == 0 {
			return
		}
		parts = append(parts, strings.TrimSpace(current.String()))
		current.Reset()
	}

	for _, paragraph := range paragraphs {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		candidate := paragraph
		if current.Len() > 0 {
			candidate = current.String() + "\n\n" + paragraph
		}
		if len([]rune(candidate)) <= maxRunes {
			current.Reset()
			current.WriteString(candidate)
			continue
		}
		flush()
		if len([]rune(paragraph)) <= maxRunes {
			current.WriteString(paragraph)
			continue
		}
		for _, chunk := range splitLongParagraph(paragraph, maxRunes) {
			parts = append(parts, chunk)
		}
	}
	flush()

	if len(parts) == 0 {
		return []string{text}
	}
	return parts
}

func splitLongParagraph(text string, maxRunes int) []string {
	words := strings.Fields(text)
	var parts []string
	var current strings.Builder
	for _, word := range words {
		candidate := word
		if current.Len() > 0 {
			candidate = current.String() + " " + word
		}
		if len([]rune(candidate)) <= maxRunes {
			current.Reset()
			current.WriteString(candidate)
			continue
		}
		if current.Len() > 0 {
			parts = append(parts, current.String())
			current.Reset()
		}
		if len([]rune(word)) > maxRunes {
			parts = append(parts, splitByRunes(word, maxRunes)...)
			continue
		}
		current.WriteString(word)
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}

func splitByRunes(text string, maxRunes int) []string {
	runes := []rune(text)
	parts := make([]string, 0, (len(runes)/maxRunes)+1)
	for len(runes) > 0 {
		end := maxRunes
		if len(runes) < end {
			end = len(runes)
		}
		parts = append(parts, string(runes[:end]))
		runes = runes[end:]
	}
	return parts
}

func cleanLine(text string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(text)), " ")
}

func dishSpicyLabel(value string) string {
	switch dish.SpicyLevel(value) {
	case dish.SpicyNone:
		return "🙂 Без острого"
	case dish.SpicyMild:
		return "🌶 Немного острое"
	case dish.SpicyHot:
		return "🌶🌶 Можно поострее"
	default:
		return "🌶 Острота не указана"
	}
}
