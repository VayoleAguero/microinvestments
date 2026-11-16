// Command coursegen собирает учебный контент курса из db/content/course/*.json в:
//   - db/seeds/001_learning.sql — идемпотентный seed (выполняется job'ом db-migrate);
//   - contracts/fixtures/learning_answer_key.json — ключ ответов для автотестов;
//   - mobile/integration_test/fixtures/learning_answers.dart — то же для Flutter integration test.
//
// Запуск из services/api-go:
//
//	go run ./cmd/coursegen            # перезаписать файлы
//	go run ./cmd/coursegen -check     # exit 1, если файлы устарели
//
// Курсов может быть несколько (E5): список — в _course.json, файл раздела указывает свой курс.
// Разделы одного курса идут подряд, курсы — в порядке _course.json; нумерация разделов и
// модулей сквозная по всем курсам.
//
// UUID детерминированы номерами (курс K, раздел U, модуль M, вопрос Q, вариант O, карточка C):
//
//	курс     60000000-0000-4000-8000-<K>
//	раздел  40000000-0000-4000-8000-<U>          модуль 10000000-0000-4000-8000-<M>
//	вопрос   20000000-0000-4000-8000-<M*10+Q>     вариант 30000000-0000-4000-8000-<M*100+Q*10+O>
//	карточка 50000000-0000-4000-8000-<M*10+C>
//
// (число — десятичное, дополненное нулями до 12 знаков). Так сохраняются идентификаторы
// модулей 1–3 и их вопросов из первой версии seed: на них ссылаются сохранённые попытки.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// Пути относительно корня репозитория.
const (
	contentDir    = "db/content/course"
	seedPath      = "db/seeds/001_learning.sql"
	answerKeyPath = "contracts/fixtures/learning_answer_key.json"
	dartPath      = "mobile/integration_test/fixtures/learning_answers.dart"
)

// Ограничения контента (инструкция E1 §2.2, §3).
const (
	questionsPerLesson = 5
	minCards, maxCards = 4, 9
	minOptions         = 3
	maxOptions         = 4
	maxCardRunes       = 700
)

// CourseRuleType — rule_type достижения за курс: выдаётся, когда пройдены все модули курса;
// какой код у какого курса — learning_courses.completion_achievement_code.
const CourseRuleType = "COURSE_COMPLETED"

// UnitRuleType — rule_type достижений за раздел (achievement_definitions.rule_type).
const UnitRuleType = "UNIT_COMPLETED"

// UnitAchievementCode — код достижения за раздел: UNIT_COMPLETED_ + slug в верхнем регистре
// с «_» вместо «-». То же правило применяет internal/achievements (SQL), поэтому отдельная
// связь «достижение → раздел» в БД не нужна.
func UnitAchievementCode(slug string) string {
	return "UNIT_COMPLETED_" + strings.ToUpper(strings.ReplaceAll(slug, "-", "_"))
}

// forbiddenWords — названия реальных банков, брокеров, бирж и призывы купить: курс учебный,
// без рекомендаций конкретных продуктов (AGENTS.md: «никаких реальных денег/брокеров»).
var forbiddenWords = []string{
	"тинькофф", "т-банк", "сбербанк", "втб", "альфа-банк", "газпромбанк", "райффайзен",
	"финам", "бкс", "фридом", "freedom", "interactive brokers", "binance", "bybit",
	"купите", "покупайте", "рекомендуем купить", "рекомендуем вложить",
}

var cardKinds = map[string]bool{"text": true, "example": true, "tip": true, "term": true, "warning": true}

type achievement struct {
	Code        string `json:"code"`
	Title       string `json:"title"`
	Description string `json:"description"`
	RuleType    string `json:"rule_type"`
	Threshold   int    `json:"threshold"`
}

type card struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

type question struct {
	Prompt      string   `json:"prompt"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"` // 1-based
	Explanation string   `json:"explanation"`
}

type lesson struct {
	Module    int        `json:"module"`
	Slug      string     `json:"slug"`
	Title     string     `json:"title"`
	Summary   string     `json:"summary"`
	Minutes   int        `json:"minutes"`
	Body      string     `json:"body"`
	Cards     []card     `json:"cards"`
	Questions []question `json:"questions"`

	order int // сквозной display_order, вычисляется
}

type course struct {
	Slug                  string `json:"slug"`
	Title                 string `json:"title"`
	Description           string `json:"description"`
	CompletionAchievement string `json:"completion_achievement"`

	order int // display_order — порядок в _course.json
}

type unit struct {
	Course      string      `json:"course"`
	Unit        int         `json:"unit"`
	Slug        string      `json:"slug"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Achievement achievement `json:"achievement"`
	Lessons     []lesson    `json:"lessons"`
}

// Course — весь учебный контент (все курсы), загруженный и проверенный.
type Course struct {
	Courses      []course
	Units        []unit
	Achievements []achievement // общие + по разделам
}

func main() {
	root := flag.String("root", "../..", "корень репозитория")
	check := flag.Bool("check", false, "только проверить, что сгенерированные файлы актуальны")
	flag.Parse()

	c, err := Load(filepath.Join(*root, contentDir))
	if err != nil {
		fmt.Fprintln(os.Stderr, "coursegen:", err)
		os.Exit(1)
	}
	outputs := Render(c)
	stale := false
	for _, rel := range sortedKeys(outputs) {
		path := filepath.Join(*root, rel)
		if *check {
			old, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(old, outputs[rel]) {
				fmt.Fprintf(os.Stderr, "coursegen: %s устарел — запустите go run ./cmd/coursegen\n", rel)
				stale = true
			}
			continue
		}
		if err := os.WriteFile(path, outputs[rel], 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "coursegen:", err)
			os.Exit(1)
		}
		fmt.Println("coursegen: записан", rel)
	}
	if stale {
		os.Exit(1)
	}
	fmt.Printf("coursegen: %d разделов, %d уроков\n", len(c.Units), c.lessonCount())
}

func (c Course) lessonCount() int {
	n := 0
	for _, u := range c.Units {
		n += len(u.Lessons)
	}
	return n
}

// Load читает _course.json и NN-*.json из dir (разделы — в порядке имён файлов) и проверяет контент.
func Load(dir string) (Course, error) {
	var c Course
	var meta struct {
		Courses      []course      `json:"courses"`
		Achievements []achievement `json:"achievements"`
	}
	if err := readJSON(filepath.Join(dir, "_course.json"), &meta); err != nil {
		return c, err
	}
	files, err := filepath.Glob(filepath.Join(dir, "[0-9][0-9]-*.json"))
	if err != nil {
		return c, err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return c, errors.New("нет файлов разделов")
	}
	for _, f := range files {
		var u unit
		if err := readJSON(f, &u); err != nil {
			return c, err
		}
		c.Units = append(c.Units, u)
	}
	c.Courses, c.Achievements = meta.Courses, meta.Achievements
	for i := range c.Courses {
		c.Courses[i].order = i + 1
	}
	for _, u := range c.Units {
		a := u.Achievement
		a.RuleType = UnitRuleType // правило — «пройдены все модули раздела»; раздел задаёт файл
		c.Achievements = append(c.Achievements, a)
	}
	order := 0
	for ui := range c.Units {
		for li := range c.Units[ui].Lessons {
			order++
			c.Units[ui].Lessons[li].order = order
		}
	}
	return c, c.validate()
}

func readJSON(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return nil
}

func (c Course) validate() error {
	var errs []string
	fail := func(format string, a ...any) { errs = append(errs, fmt.Sprintf(format, a...)) }
	blank := func(s string) bool { return strings.TrimSpace(s) == "" }

	modules, slugs, codes := map[int]bool{}, map[string]bool{}, map[string]bool{}
	courseIdx := map[string]int{}
	for i, k := range c.Courses {
		if blank(k.Slug) || blank(k.Title) || blank(k.Description) || blank(k.CompletionAchievement) {
			fail("курс %d: пустые slug/title/description/completion_achievement", i+1)
		}
		if _, dup := courseIdx[k.Slug]; dup {
			fail("курс %q: повторный slug", k.Slug)
		}
		courseIdx[k.Slug] = i
	}
	if len(c.Courses) == 0 {
		fail("нет ни одного курса в _course.json")
	}
	// Разделы курса идут подряд, курсы — в порядке _course.json, у каждого курса есть разделы.
	prevCourse, seenCourses := -1, map[int]bool{}
	for _, u := range c.Units {
		ci, ok := courseIdx[u.Course]
		switch {
		case !ok:
			fail("раздел %d: неизвестный курс %q", u.Unit, u.Course)
		case ci < prevCourse || (ci != prevCourse && seenCourses[ci]):
			fail("раздел %d: разделы курса %q должны идти подряд и в порядке курсов", u.Unit, u.Course)
		default:
			prevCourse, seenCourses[ci] = ci, true
		}
	}
	for i, k := range c.Courses {
		if !seenCourses[i] {
			fail("курс %q: нет разделов", k.Slug)
		}
	}
	for i, u := range c.Units {
		if u.Unit != i+1 {
			fail("раздел %q: номер %d, ожидался %d (нумерация по файлам подряд)", u.Slug, u.Unit, i+1)
		}
		if blank(u.Slug) || blank(u.Title) || blank(u.Description) || slugs["unit:"+u.Slug] {
			fail("раздел %d: пустой или повторный slug/title/description", u.Unit)
		}
		slugs["unit:"+u.Slug] = true
		if len(u.Lessons) == 0 {
			fail("раздел %d: нет уроков", u.Unit)
		}
		if want := UnitAchievementCode(u.Slug); u.Achievement.Code != want {
			fail("раздел %d: код достижения %q, по правилу нужен %q", u.Unit, u.Achievement.Code, want)
		}
		for _, l := range u.Lessons {
			p := fmt.Sprintf("урок %d (%s)", l.Module, l.Slug)
			if l.Module < 1 || l.Module > 99 || modules[l.Module] {
				fail("%s: номер модуля вне 1..99 или повторяется", p)
			}
			modules[l.Module] = true
			if blank(l.Slug) || slugs[l.Slug] {
				fail("%s: пустой или повторный slug", p)
			}
			slugs[l.Slug] = true
			if blank(l.Title) || blank(l.Summary) || blank(l.Body) {
				fail("%s: пустые title/summary/body", p)
			}
			if l.Minutes < 1 || l.Minutes > 30 {
				fail("%s: minutes вне 1..30", p)
			}
			if len(l.Cards) < minCards || len(l.Cards) > maxCards {
				fail("%s: карточек %d, нужно %d..%d", p, len(l.Cards), minCards, maxCards)
			}
			for ci, cd := range l.Cards {
				if !cardKinds[cd.Kind] || blank(cd.Title) || blank(cd.Body) {
					fail("%s, карточка %d: неверный kind или пустой текст", p, ci+1)
				}
				if n := utf8.RuneCountInString(cd.Body); n > maxCardRunes {
					fail("%s, карточка %d: %d символов (> %d)", p, ci+1, n, maxCardRunes)
				}
			}
			if len(l.Questions) != questionsPerLesson {
				fail("%s: вопросов %d, нужно %d", p, len(l.Questions), questionsPerLesson)
			}
			for qi, q := range l.Questions {
				if blank(q.Prompt) || blank(q.Explanation) {
					fail("%s, вопрос %d: пустой prompt/explanation", p, qi+1)
				}
				if len(q.Options) < minOptions || len(q.Options) > maxOptions {
					fail("%s, вопрос %d: вариантов %d, нужно %d..%d", p, qi+1, len(q.Options), minOptions, maxOptions)
				}
				if q.Correct < 1 || q.Correct > len(q.Options) {
					fail("%s, вопрос %d: correct вне диапазона", p, qi+1)
				}
				seen := map[string]bool{}
				for _, o := range q.Options {
					if blank(o) || seen[o] {
						fail("%s, вопрос %d: пустой или повторный вариант", p, qi+1)
					}
					seen[o] = true
				}
			}
		}
	}
	for _, a := range c.Achievements {
		if blank(a.Code) || blank(a.Title) || blank(a.Description) || blank(a.RuleType) || codes[a.Code] {
			fail("достижение %q: пустые поля или повторный code", a.Code)
		}
		codes[a.Code] = true
	}
	for _, k := range c.Courses {
		ok := false
		for _, a := range c.Achievements {
			ok = ok || (a.Code == k.CompletionAchievement && a.RuleType == CourseRuleType)
		}
		if !ok {
			fail("курс %q: нет достижения %q с rule_type %s", k.Slug, k.CompletionAchievement, CourseRuleType)
		}
	}
	for _, text := range c.texts() {
		lower := strings.ToLower(text)
		for _, word := range forbiddenWords {
			if strings.Contains(lower, word) {
				fail("запрещённое слово %q (реальные бренды и призывы купить недопустимы): %.60s…", word, text)
			}
		}
	}
	if len(errs) > 0 {
		return errors.New("контент курса не прошёл проверку:\n  " + strings.Join(errs, "\n  "))
	}
	return nil
}

func id(prefix string, n int) string { return fmt.Sprintf("%s-0000-4000-8000-%012d", prefix, n) }

func courseID(k int) string       { return id("60000000", k) }
func unitID(u int) string         { return id("40000000", u) }
func moduleID(m int) string       { return id("10000000", m) }
func questionID(m, q int) string  { return id("20000000", m*10+q) }
func optionID(m, q, o int) string { return id("30000000", m*100+q*10+o) }
func cardID(m, c int) string      { return id("50000000", m*10+c) }
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Render строит содержимое всех генерируемых файлов.
func Render(c Course) map[string][]byte {
	return map[string][]byte{
		seedPath:      renderSeed(c),
		answerKeyPath: renderAnswerKey(c),
		dartPath:      renderDart(c),
	}
}

// sqlString — строковый литерал PostgreSQL. Многострочный текст — E'…' с \n.
func sqlString(s string) string {
	q := strings.ReplaceAll(s, "'", "''")
	if strings.ContainsAny(s, "\n\\") {
		q = strings.ReplaceAll(q, `\`, `\\`)
		q = strings.ReplaceAll(q, "\n", `\n`)
		return "E'" + q + "'"
	}
	return "'" + q + "'"
}

func renderSeed(c Course) []byte {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	var moduleIDs []string
	for _, u := range c.Units {
		for _, l := range u.Lessons {
			moduleIDs = append(moduleIDs, "'"+moduleID(l.Module)+"'")
		}
	}
	inModules := "(" + strings.Join(moduleIDs, ", ") + ")"

	w("-- СГЕНЕРИРОВАНО services/api-go/cmd/coursegen из db/content/course/*.json — не редактировать вручную.\n")
	w("-- Учебный курс MicroInvest Edu: %d разделов, %d уроков, по %d вопросов. Идемпотентен:\n", len(c.Units), c.lessonCount(), questionsPerLesson)
	w("-- фиксированные UUID + ON CONFLICT DO UPDATE. Тексты учебные, без рекомендаций покупать конкретные активы.\n")
	w("-- Ключ ответов для автотестов — contracts/fixtures/learning_answer_key.json.\n\n")
	w("BEGIN;\n\n")
	w("-- display_order уникален: сначала уводим текущие значения во временный диапазон,\n")
	w("-- чтобы перестановка уроков не нарушила UNIQUE посреди upsert.\n")
	w("UPDATE learning_courses SET display_order = display_order + 1000 WHERE display_order < 1000;\n")
	w("UPDATE learning_units SET display_order = display_order + 1000 WHERE display_order < 1000;\n")
	w("UPDATE learning_modules SET display_order = display_order + 1000 WHERE display_order < 1000;\n\n")

	w("-- Справочник достижений — до курсов: learning_courses ссылается на код достижения за курс.\n")
	w("INSERT INTO achievement_definitions (code, title, description, rule_type) VALUES\n")
	for i, a := range c.Achievements {
		w("(%s, %s, %s, %s)%s\n", sqlString(a.Code), sqlString(a.Title), sqlString(a.Description), sqlString(a.RuleType), sep(i, len(c.Achievements)))
	}
	w("ON CONFLICT (code) DO UPDATE SET\n    title = EXCLUDED.title, description = EXCLUDED.description, rule_type = EXCLUDED.rule_type;\n\n")

	w("INSERT INTO learning_courses (id, slug, title, description, display_order, completion_achievement_code) VALUES\n")
	for i, k := range c.Courses {
		w("(%s, %s, %s, %s, %d, %s)%s\n", sqlString(courseID(k.order)), sqlString(k.Slug), sqlString(k.Title),
			sqlString(k.Description), k.order, sqlString(k.CompletionAchievement), sep(i, len(c.Courses)))
	}
	w("ON CONFLICT (id) DO UPDATE SET\n    slug = EXCLUDED.slug, title = EXCLUDED.title, description = EXCLUDED.description,\n")
	w("    display_order = EXCLUDED.display_order, completion_achievement_code = EXCLUDED.completion_achievement_code;\n\n")

	w("INSERT INTO learning_units (id, slug, title, description, display_order, course_id) VALUES\n")
	for i, u := range c.Units {
		w("(%s, %s, %s, %s, %d, %s)%s\n", sqlString(unitID(u.Unit)), sqlString(u.Slug), sqlString(u.Title),
			sqlString(u.Description), u.Unit, sqlString(courseID(c.courseOrder(u.Course))), sep(i, len(c.Units)))
	}
	w("ON CONFLICT (id) DO UPDATE SET\n    slug = EXCLUDED.slug, title = EXCLUDED.title,\n")
	w("    description = EXCLUDED.description, display_order = EXCLUDED.display_order, course_id = EXCLUDED.course_id;\n\n")

	w("INSERT INTO learning_modules (id, slug, title, body, display_order, is_published, unit_id, summary, estimated_minutes) VALUES\n")
	n, total := 0, c.lessonCount()
	for _, u := range c.Units {
		for _, l := range u.Lessons {
			n++
			w("(%s, %s, %s,\n %s,\n %d, true, %s, %s, %d)%s\n", sqlString(moduleID(l.Module)), sqlString(l.Slug), sqlString(l.Title),
				sqlString(l.Body), l.order, sqlString(unitID(u.Unit)), sqlString(l.Summary), l.Minutes, sep(n-1, total))
		}
	}
	w("ON CONFLICT (id) DO UPDATE SET\n    slug = EXCLUDED.slug, title = EXCLUDED.title, body = EXCLUDED.body,\n")
	w("    display_order = EXCLUDED.display_order, is_published = EXCLUDED.is_published,\n")
	w("    unit_id = EXCLUDED.unit_id, summary = EXCLUDED.summary, estimated_minutes = EXCLUDED.estimated_minutes;\n\n")

	w("-- Карточки не имеют внешних ссылок: пересоздаём, чтобы удалённые из контента исчезли.\n")
	w("DELETE FROM lesson_cards WHERE module_id IN %s;\n", inModules)
	w("INSERT INTO lesson_cards (id, module_id, display_order, kind, title, body) VALUES\n")
	n, total = 0, 0
	for _, u := range c.Units {
		for _, l := range u.Lessons {
			total += len(l.Cards)
		}
	}
	for _, u := range c.Units {
		for _, l := range u.Lessons {
			for ci, cd := range l.Cards {
				n++
				w("(%s, %s, %d, %s, %s, %s)%s\n", sqlString(cardID(l.Module, ci+1)), sqlString(moduleID(l.Module)), ci+1,
					sqlString(cd.Kind), sqlString(cd.Title), sqlString(cd.Body), sep(n-1, total))
			}
		}
	}
	w(";\n\n")

	w("INSERT INTO quiz_questions (id, module_id, prompt, display_order, explanation) VALUES\n")
	n, total = 0, c.lessonCount()*questionsPerLesson
	for _, u := range c.Units {
		for _, l := range u.Lessons {
			for qi, q := range l.Questions {
				n++
				w("(%s, %s, %s, %d, %s)%s\n", sqlString(questionID(l.Module, qi+1)), sqlString(moduleID(l.Module)),
					sqlString(q.Prompt), qi+1, sqlString(q.Explanation), sep(n-1, total))
			}
		}
	}
	w("ON CONFLICT (id) DO UPDATE SET\n    module_id = EXCLUDED.module_id, prompt = EXCLUDED.prompt,\n")
	w("    display_order = EXCLUDED.display_order, explanation = EXCLUDED.explanation;\n\n")

	w("-- Сначала снимаем флаг правильности, чтобы частичный индекс «один верный вариант»\n")
	w("-- не сработал при переносе правильного ответа на другой вариант при обновлении seed.\n")
	w("UPDATE quiz_options SET is_correct = false\nWHERE question_id IN (SELECT id FROM quiz_questions WHERE module_id IN %s);\n\n", inModules)
	w("INSERT INTO quiz_options (id, question_id, label, is_correct, display_order) VALUES\n")
	n, total = 0, 0
	for _, u := range c.Units {
		for _, l := range u.Lessons {
			for _, q := range l.Questions {
				total += len(q.Options)
			}
		}
	}
	for _, u := range c.Units {
		for _, l := range u.Lessons {
			w("-- %s\n", l.Slug)
			for qi, q := range l.Questions {
				for oi, o := range q.Options {
					n++
					w("(%s, %s, %s, %t, %d)%s\n", sqlString(optionID(l.Module, qi+1, oi+1)), sqlString(questionID(l.Module, qi+1)),
						sqlString(o), oi+1 == q.Correct, oi+1, sep(n-1, total))
				}
			}
		}
	}
	w("ON CONFLICT (id) DO UPDATE SET\n    question_id = EXCLUDED.question_id, label = EXCLUDED.label,\n")
	w("    is_correct = EXCLUDED.is_correct, display_order = EXCLUDED.display_order;\n\n")
	w("COMMIT;\n")
	return []byte(b.String())
}

// courseOrder — номер курса (display_order) по slug; 0, если курса нет (validate это не пропустит).
func (c Course) courseOrder(slug string) int {
	for _, k := range c.Courses {
		if k.Slug == slug {
			return k.order
		}
	}
	return 0
}

func sep(i, n int) string {
	if i == n-1 {
		return ""
	}
	return ","
}

type keyModule struct {
	ModuleID     string            `json:"module_id"`
	Slug         string            `json:"slug"`
	DisplayOrder int               `json:"display_order"`
	UnitID       string            `json:"unit_id"`
	CourseID     string            `json:"course_id"`
	Correct      map[string]string `json:"correct"`
	Wrong        map[string]string `json:"wrong"`
}

func renderAnswerKey(c Course) []byte {
	out := struct {
		Comment string      `json:"_comment"`
		Modules []keyModule `json:"modules"`
	}{Comment: "СГЕНЕРИРОВАНО cmd/coursegen. Ключ ответов учебного seed (db/seeds/001_learning.sql) — ТОЛЬКО для автотестов. Через API не отдаётся. Модули — в порядке display_order."}
	for _, u := range c.Units {
		for _, l := range u.Lessons {
			km := keyModule{ModuleID: moduleID(l.Module), Slug: l.Slug, DisplayOrder: l.order, UnitID: unitID(u.Unit),
				CourseID: courseID(c.courseOrder(u.Course)), Correct: map[string]string{}, Wrong: map[string]string{}}
			for qi, q := range l.Questions {
				km.Correct[questionID(l.Module, qi+1)] = optionID(l.Module, qi+1, q.Correct)
				wrong := 1
				if q.Correct == 1 {
					wrong = 2
				}
				km.Wrong[questionID(l.Module, qi+1)] = optionID(l.Module, qi+1, wrong)
			}
			out.Modules = append(out.Modules, km)
		}
	}
	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		panic(err) // структура фиксирована, ошибка невозможна
	}
	return append(raw, '\n')
}

func renderDart(c Course) []byte {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("// СГЕНЕРИРОВАНО services/api-go/cmd/coursegen — не редактировать вручную.\n\n")
	w("/// Правильные ответы учебных тестов для интеграционного сценария.\n///\n")
	w("/// Тест берёт их НЕ из API (клиент правильных ответов не знает), а из этого fixture,\n")
	w("/// сгенерированного из того же контента, что и `db/seeds/001_learning.sql`.\n")
	w("/// Порядок модулей — порядок прохождения курса (display_order).\n")
	w("const learningModules = <String, Map<String, String>>{\n")
	for _, u := range c.Units {
		for _, l := range u.Lessons {
			w("  // %d. %s\n", l.order, l.Title)
			w("  '%s': {\n", moduleID(l.Module))
			for qi, q := range l.Questions {
				w("    '%s':\n        '%s',\n", questionID(l.Module, qi+1), optionID(l.Module, qi+1, q.Correct))
			}
			w("  },\n")
		}
	}
	w("};\n")
	return []byte(b.String())
}

// texts — все тексты курса, которые видит пользователь.
func (c Course) texts() []string {
	var out []string
	for _, k := range c.Courses {
		out = append(out, k.Title, k.Description)
	}
	for _, u := range c.Units {
		out = append(out, u.Title, u.Description, u.Achievement.Title, u.Achievement.Description)
		for _, l := range u.Lessons {
			out = append(out, l.Title, l.Summary, l.Body)
			for _, cd := range l.Cards {
				out = append(out, cd.Title, cd.Body)
			}
			for _, q := range l.Questions {
				out = append(out, q.Prompt, q.Explanation)
				out = append(out, q.Options...)
			}
		}
	}
	for _, a := range c.Achievements {
		out = append(out, a.Title, a.Description)
	}
	return out
}
