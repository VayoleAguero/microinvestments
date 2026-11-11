// Package learning — учебные модули, серверная оценка тестов и прогресс (мастер-план §5.6–5.7, §6.6).
//
// Защита ключей ответов структурная: публичные DTO этого файла не имеют поля правильности,
// SQL публичного чтения не выбирает is_correct, а ключ оценки (grading.go) — неэкспортируемый
// тип без json-тегов, который никогда не сериализуется.
package learning

// Статусы модуля для пользователя (ModuleStatus в OpenAPI).
const (
	StatusNotStarted = "not_started"
	StatusPassed     = "passed"
)

// ModuleSummary — элемент списка модулей.
type ModuleSummary struct {
	ID           string `json:"id"`
	Slug         string `json:"slug"`
	Title        string `json:"title"`
	DisplayOrder int    `json:"display_order"`
	Status       string `json:"status"`
}

// PublicOption — вариант ответа без признака правильности.
type PublicOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// PublicQuestion — вопрос теста.
type PublicQuestion struct {
	ID           string         `json:"id"`
	Prompt       string         `json:"prompt"`
	DisplayOrder int            `json:"display_order"`
	Options      []PublicOption `json:"options"`
}

// ModuleDetail — текст урока и вопросы.
type ModuleDetail struct {
	ID           string           `json:"id"`
	Slug         string           `json:"slug"`
	Title        string           `json:"title"`
	Body         string           `json:"body"`
	DisplayOrder int              `json:"display_order"`
	Status       string           `json:"status"`
	Questions    []PublicQuestion `json:"questions"`
}

// Progress — прогресс обучения.
type Progress struct {
	TotalModules    int `json:"total_modules"`
	PassedModules   int `json:"passed_modules"`
	ProgressPercent int `json:"progress_percent"`
}

func statusOf(passed bool) string {
	if passed {
		return StatusPassed
	}
	return StatusNotStarted
}
