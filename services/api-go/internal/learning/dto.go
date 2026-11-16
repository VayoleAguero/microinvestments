// Package learning — учебный курс: разделы, модули с карточками, серверная оценка тестов,
// последовательное открытие уроков и прогресс (мастер-план §5.6–5.7, §6.6; доработка E1).
//
// Защита ключей ответов структурная: публичные DTO этого файла не имеют поля правильности
// и пояснений, SQL публичного чтения не выбирает is_correct и explanation, а ключ оценки
// (grading.go) — неэкспортируемый тип без json-тегов. Правильные ответы и пояснения попадают
// только в разбор (QuestionResult) уже отправленной попытки.
package learning

// Статусы модуля для пользователя (ModuleStatus в OpenAPI).
const (
	StatusNotStarted = "not_started"
	StatusPassed     = "passed"
	StatusLocked     = "locked"
)

// ModuleSummary — элемент списка модулей.
type ModuleSummary struct {
	ID               string `json:"id"`
	Slug             string `json:"slug"`
	Title            string `json:"title"`
	DisplayOrder     int    `json:"display_order"`
	Status           string `json:"status"`
	UnitID           string `json:"unit_id"`
	Summary          string `json:"summary"`
	EstimatedMinutes int    `json:"estimated_minutes"`
	CourseID         string `json:"course_id"`
}

// PublicOption — вариант ответа без признака правильности.
type PublicOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// PublicQuestion — вопрос теста без пояснения.
type PublicQuestion struct {
	ID           string         `json:"id"`
	Prompt       string         `json:"prompt"`
	DisplayOrder int            `json:"display_order"`
	Options      []PublicOption `json:"options"`
}

// LessonCard — карточка урока.
type LessonCard struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	DisplayOrder int    `json:"display_order"`
}

// ModuleDetail — урок: вводный текст, карточки и вопросы.
type ModuleDetail struct {
	ID               string           `json:"id"`
	Slug             string           `json:"slug"`
	Title            string           `json:"title"`
	Body             string           `json:"body"`
	DisplayOrder     int              `json:"display_order"`
	Status           string           `json:"status"`
	UnitID           string           `json:"unit_id"`
	Summary          string           `json:"summary"`
	EstimatedMinutes int              `json:"estimated_minutes"`
	Cards            []LessonCard     `json:"cards"`
	Questions        []PublicQuestion `json:"questions"`
	CourseID         string           `json:"course_id"`
}

// CourseUnit — раздел курса с модулями.
type CourseUnit struct {
	ID            string          `json:"id"`
	Slug          string          `json:"slug"`
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	DisplayOrder  int             `json:"display_order"`
	TotalModules  int             `json:"total_modules"`
	PassedModules int             `json:"passed_modules"`
	Modules       []ModuleSummary `json:"modules"`
}

// Course — курс целиком.
type Course struct {
	ID            string       `json:"id"`
	Slug          string       `json:"slug"`
	Title         string       `json:"title"`
	Description   string       `json:"description"`
	Units         []CourseUnit `json:"units"`
	TotalModules  int          `json:"total_modules"`
	PassedModules int          `json:"passed_modules"`
}

// CourseSummary — курс в списке со сводным прогрессом пользователя (E5).
type CourseSummary struct {
	ID            string `json:"id"`
	Slug          string `json:"slug"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	DisplayOrder  int    `json:"display_order"`
	TotalModules  int    `json:"total_modules"`
	PassedModules int    `json:"passed_modules"`
	TotalUnits    int    `json:"total_units"`
	PassedUnits   int    `json:"passed_units"`
}

// Progress — прогресс обучения.
type Progress struct {
	TotalModules    int `json:"total_modules"`
	PassedModules   int `json:"passed_modules"`
	ProgressPercent int `json:"progress_percent"`
	TotalUnits      int `json:"total_units"`
	PassedUnits     int `json:"passed_units"`
}

// moduleStatus — статус по факту прохождения модуля и предыдущего модуля курса.
// prevPassed == nil означает, что модуль первый в своём курсе.
func moduleStatus(passed bool, prevPassed *bool) string {
	switch {
	case passed:
		return StatusPassed
	case prevPassed == nil || *prevPassed:
		return StatusNotStarted
	default:
		return StatusLocked
	}
}
