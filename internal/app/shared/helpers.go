package shared

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/utils"
)

func ClampSelection(selected, count int) int {
	if count <= 0 {
		return 0
	}
	if selected < 0 {
		return 0
	}
	if selected >= count {
		return count - 1
	}

	return selected
}

func MoveSelection(selected, count, delta int) int {
	if count <= 0 {
		return 0
	}

	return ClampSelection(selected+delta, count)
}

// ClampSelectionByKey keeps the selected item when list ordering changes and falls back to the nearest index when it disappears.
func ClampSelectionByKey[T any](selected int, selectedKey string, items []T, keyFn func(T) string) (int, string) {
	if len(items) == 0 {
		return 0, ""
	}

	if selectedKey != "" {
		for index, item := range items {
			if keyFn(item) == selectedKey {
				return index, selectedKey
			}
		}
	}

	selected = ClampSelection(selected, len(items))
	return selected, keyFn(items[selected])
}

func SearchInputText(msg tea.KeyMsg) string {
	if msg.Type == tea.KeySpace {
		return " "
	}

	return string(msg.Runes)
}

func ToggleCollapsedSection(collapsed map[string]bool, key string) map[string]bool {
	if key == "" {
		return collapsed
	}
	if collapsed == nil {
		collapsed = make(map[string]bool)
	}

	if collapsed[key] {
		delete(collapsed, key)
		if len(collapsed) == 0 {
			return nil
		}
		return collapsed
	}

	collapsed[key] = true
	return collapsed
}

func ToggleMarked(marked map[string]bool, key string) map[string]bool {
	if key == "" {
		return marked
	}
	if marked == nil {
		marked = make(map[string]bool)
	}
	if marked[key] {
		delete(marked, key)
		if len(marked) == 0 {
			return nil
		}
		return marked
	}

	marked[key] = true
	return marked
}

func PruneMarked[T any](marked map[string]bool, items []T, keyFn func(T) string) map[string]bool {
	if len(marked) == 0 {
		return nil
	}

	valid := make(map[string]struct{}, len(items))
	for _, item := range items {
		key := keyFn(item)
		if key == "" {
			continue
		}
		valid[key] = struct{}{}
	}

	for key := range marked {
		if _, ok := valid[key]; !ok {
			delete(marked, key)
		}
	}

	if len(marked) == 0 {
		return nil
	}

	return marked
}

func OrderedMarkedKeys[T any](items []T, marked map[string]bool, keyFn func(T) string) []string {
	if len(marked) == 0 {
		return nil
	}

	keys := make([]string, 0, len(marked))
	for _, item := range items {
		key := keyFn(item)
		if !marked[key] {
			continue
		}

		keys = append(keys, key)
	}

	return keys
}

func PluralTarget(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}

	return fmt.Sprintf("%d %ss", count, noun)
}

func ActionSummary(output, fallback string) string {
	if value := utils.SingleLine(output); value != "" {
		return value
	}

	return fallback
}

func BeginAction(busy *bool, lastAction, lastError *string) {
	*busy = true
	ClearActionFeedback(lastAction, lastError)
}

func ClearActionFeedback(lastAction, lastError *string) {
	*lastAction = ""
	*lastError = ""
}

func SetActionError(lastAction, lastError *string, message string) {
	*lastError = message
	*lastAction = ""
}
