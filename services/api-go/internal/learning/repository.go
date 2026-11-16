package learning

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"microinvest/api/internal/repository"
)

// Repository — SQL учебного курса. Публичные запросы не выбирают quiz_options.is_correct
// и quiz_questions.explanation.
type Repository struct {
	db *sql.DB
}

// NewRepository создаёт репозиторий.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// rankedModules — опубликованные модули пользователя $1 со статусом прохождения и статусом
// предыдущего модуля того же курса (по display_order). Из пары (passed, prev_passed) статус выводит
// moduleStatus: первый модуль каждого курса открыт всегда, следующий — после прохождения предыдущего
// (E5: у курсов независимые цепочки открытия).
// Окно считается до LIMIT/OFFSET, поэтому статус на любой странице корректен.
const rankedModules = `WITH mods AS (
	SELECT m.id, m.slug, m.title, m.body, m.display_order, m.unit_id, m.summary, m.estimated_minutes, u.course_id,
	       EXISTS (SELECT 1 FROM quiz_attempts a
	               WHERE a.user_id = $1 AND a.module_id = m.id AND a.passed) AS passed
	FROM learning_modules m
	LEFT JOIN learning_units u ON u.id = m.unit_id
	WHERE m.is_published
), ranked AS (
	SELECT mods.*, lag(passed) OVER (PARTITION BY course_id ORDER BY display_order) AS prev_passed FROM mods
)
`

const summaryColumns = `id, slug, title, display_order, unit_id, summary, estimated_minutes, course_id, passed, prev_passed`

func scanSummary(sc interface{ Scan(...any) error }) (ModuleSummary, error) {
	var m ModuleSummary
	var id uuid.UUID
	var unit, course uuid.NullUUID
	var passed bool
	var prev sql.NullBool
	if err := sc.Scan(&id, &m.Slug, &m.Title, &m.DisplayOrder, &unit, &m.Summary, &m.EstimatedMinutes, &course, &passed, &prev); err != nil {
		return ModuleSummary{}, err
	}
	// раздел и курс обязательны по assert_seed; NULL → нулевой UUID
	m.ID, m.UnitID, m.CourseID = id.String(), unit.UUID.String(), course.UUID.String()
	var prevPassed *bool
	if prev.Valid {
		prevPassed = &prev.Bool
	}
	m.Status = moduleStatus(passed, prevPassed)
	return m, nil
}

// ListModules — опубликованные модули по display_order со статусом пользователя.
func (r *Repository) ListModules(ctx context.Context, userID uuid.UUID, limit, offset int) ([]ModuleSummary, error) {
	rows, err := r.db.QueryContext(ctx, rankedModules+
		`SELECT `+summaryColumns+` FROM ranked ORDER BY display_order LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("select modules: %w", err)
	}
	defer rows.Close()
	var out []ModuleSummary
	for rows.Next() {
		m, err := scanSummary(rows)
		if err != nil {
			return nil, fmt.Errorf("scan module: %w", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate modules: %w", err)
	}
	return out, nil
}

// ModuleStatus — статус опубликованного модуля для пользователя; иначе repository.ErrNotFound.
func (r *Repository) ModuleStatus(ctx context.Context, userID, moduleID uuid.UUID) (string, error) {
	m, err := scanSummary(r.db.QueryRowContext(ctx, rankedModules+
		`SELECT `+summaryColumns+` FROM ranked WHERE id = $2`, userID, moduleID))
	if errors.Is(err, sql.ErrNoRows) {
		return "", repository.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("select module status: %w", err)
	}
	return m.Status, nil
}

// GetModule — опубликованный модуль с карточками, вопросами и вариантами (без правильности
// и пояснений). Заблокированный модуль тоже читается: подсмотреть урок можно, сдать — нет.
// Неопубликованный или несуществующий — repository.ErrNotFound.
func (r *Repository) GetModule(ctx context.Context, userID, id uuid.UUID) (ModuleDetail, error) {
	var body string
	row := r.db.QueryRowContext(ctx, rankedModules+
		`SELECT `+summaryColumns+`, body FROM ranked WHERE id = $2`, userID, id)
	s, err := scanSummary(scanWithBody{row, &body})
	if errors.Is(err, sql.ErrNoRows) {
		return ModuleDetail{}, repository.ErrNotFound
	}
	if err != nil {
		return ModuleDetail{}, fmt.Errorf("select module: %w", err)
	}
	m := ModuleDetail{
		ID: s.ID, Slug: s.Slug, Title: s.Title, Body: body, DisplayOrder: s.DisplayOrder, Status: s.Status,
		UnitID: s.UnitID, Summary: s.Summary, EstimatedMinutes: s.EstimatedMinutes, CourseID: s.CourseID,
	}
	if m.Cards, err = r.cards(ctx, id); err != nil {
		return ModuleDetail{}, err
	}
	if m.Questions, err = r.questions(ctx, id); err != nil {
		return ModuleDetail{}, err
	}
	return m, nil
}

// scanWithBody добавляет колонку body после колонок summaryColumns.
type scanWithBody struct {
	row  *sql.Row
	body *string
}

func (s scanWithBody) Scan(dest ...any) error { return s.row.Scan(append(dest, s.body)...) }

func (r *Repository) cards(ctx context.Context, moduleID uuid.UUID) ([]LessonCard, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, kind, title, body, display_order FROM lesson_cards
		 WHERE module_id = $1 ORDER BY display_order`, moduleID)
	if err != nil {
		return nil, fmt.Errorf("select cards: %w", err)
	}
	defer rows.Close()
	out := []LessonCard{}
	for rows.Next() {
		var c LessonCard
		var id uuid.UUID
		if err := rows.Scan(&id, &c.Kind, &c.Title, &c.Body, &c.DisplayOrder); err != nil {
			return nil, fmt.Errorf("scan card: %w", err)
		}
		c.ID = id.String()
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cards: %w", err)
	}
	return out, nil
}

// questions — вопросы и варианты по порядку одним запросом. is_correct и explanation
// сознательно не выбираются.
func (r *Repository) questions(ctx context.Context, moduleID uuid.UUID) ([]PublicQuestion, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT q.id, q.prompt, q.display_order, o.id, o.label
		 FROM quiz_questions q
		 JOIN quiz_options o ON o.question_id = q.id
		 WHERE q.module_id = $1
		 ORDER BY q.display_order, o.display_order`, moduleID)
	if err != nil {
		return nil, fmt.Errorf("select questions: %w", err)
	}
	defer rows.Close()
	out := []PublicQuestion{}
	for rows.Next() {
		var qid, oid uuid.UUID
		var prompt, label string
		var order int
		if err := rows.Scan(&qid, &prompt, &order, &oid, &label); err != nil {
			return nil, fmt.Errorf("scan question: %w", err)
		}
		if n := len(out); n == 0 || out[n-1].ID != qid.String() {
			out = append(out, PublicQuestion{ID: qid.String(), Prompt: prompt, DisplayOrder: order, Options: []PublicOption{}})
		}
		q := &out[len(out)-1]
		q.Options = append(q.Options, PublicOption{ID: oid.String(), Label: label})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate questions: %w", err)
	}
	return out, nil
}

// hasPublished — курс c, у которого есть хотя бы один опубликованный модуль.
const hasPublished = `EXISTS (SELECT 1 FROM learning_units u JOIN learning_modules m ON m.unit_id = u.id
	                     WHERE u.course_id = c.id AND m.is_published)`

// Courses — курсы по display_order со сводным прогрессом пользователя (E5). Курсы без
// опубликованных модулей не возвращаются. Раздел пройден, если пройдены все его модули.
func (r *Repository) Courses(ctx context.Context, userID uuid.UUID, limit, offset int) ([]CourseSummary, error) {
	rows, err := r.db.QueryContext(ctx, rankedModules+`, units AS (
		SELECT unit_id, course_id, bool_and(passed) AS done FROM mods GROUP BY unit_id, course_id)
		SELECT c.id, c.slug, c.title, c.description, c.display_order,
		       (SELECT count(*) FROM mods WHERE mods.course_id = c.id),
		       (SELECT count(*) FROM mods WHERE mods.course_id = c.id AND mods.passed),
		       (SELECT count(*) FROM units WHERE units.course_id = c.id),
		       (SELECT count(*) FROM units WHERE units.course_id = c.id AND units.done)
		FROM learning_courses c
		WHERE `+hasPublished+`
		ORDER BY c.display_order
		LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("select courses: %w", err)
	}
	defer rows.Close()
	var out []CourseSummary
	for rows.Next() {
		var c CourseSummary
		var id uuid.UUID
		if err := rows.Scan(&id, &c.Slug, &c.Title, &c.Description, &c.DisplayOrder,
			&c.TotalModules, &c.PassedModules, &c.TotalUnits, &c.PassedUnits); err != nil {
			return nil, fmt.Errorf("scan course: %w", err)
		}
		c.ID = id.String()
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate courses: %w", err)
	}
	return out, nil
}

// Course — курс courseID (nil — первый по display_order): разделы по display_order с
// опубликованными модулями и статусами пользователя. Разделы без опубликованных модулей не
// возвращаются. Нет курса или в нём нет опубликованных модулей — repository.ErrNotFound.
func (r *Repository) Course(ctx context.Context, userID uuid.UUID, courseID *uuid.UUID) (Course, error) {
	var c Course
	var cid uuid.UUID
	err := r.db.QueryRowContext(ctx,
		`SELECT c.id, c.slug, c.title, c.description FROM learning_courses c
		 WHERE ($1::uuid IS NULL OR c.id = $1) AND `+hasPublished+`
		 ORDER BY c.display_order LIMIT 1`, courseID).Scan(&cid, &c.Slug, &c.Title, &c.Description)
	if errors.Is(err, sql.ErrNoRows) {
		return Course{}, repository.ErrNotFound
	}
	if err != nil {
		return Course{}, fmt.Errorf("select course: %w", err)
	}
	c.ID, c.Units = cid.String(), []CourseUnit{}
	rows, err := r.db.QueryContext(ctx,
		`SELECT u.id, u.slug, u.title, u.description, u.display_order
		 FROM learning_units u
		 WHERE u.course_id = $1
		   AND EXISTS (SELECT 1 FROM learning_modules m WHERE m.unit_id = u.id AND m.is_published)
		 ORDER BY u.display_order`, cid)
	if err != nil {
		return Course{}, fmt.Errorf("select units: %w", err)
	}
	defer rows.Close()
	index := map[string]int{}
	for rows.Next() {
		var u CourseUnit
		var id uuid.UUID
		if err := rows.Scan(&id, &u.Slug, &u.Title, &u.Description, &u.DisplayOrder); err != nil {
			return Course{}, fmt.Errorf("scan unit: %w", err)
		}
		u.ID, u.Modules = id.String(), []ModuleSummary{}
		index[u.ID] = len(c.Units)
		c.Units = append(c.Units, u)
	}
	if err := rows.Err(); err != nil {
		return Course{}, fmt.Errorf("iterate units: %w", err)
	}
	modules, err := r.ListModules(ctx, userID, 1000, 0)
	if err != nil {
		return Course{}, err
	}
	for _, m := range modules {
		i, ok := index[m.UnitID]
		if !ok {
			continue // модуль другого курса или без раздела (assert_seed последнего не допускает)
		}
		u := &c.Units[i]
		u.Modules = append(u.Modules, m)
		u.TotalModules++
		c.TotalModules++
		if m.Status == StatusPassed {
			u.PassedModules++
			c.PassedModules++
		}
	}
	return c, nil
}

// Progress — число опубликованных модулей и разделов и пройденных пользователем.
// progress_percent = passed*100/total (целочисленно, 0 при total=0). Раздел пройден,
// если пройдены все его опубликованные модули.
func (r *Repository) Progress(ctx context.Context, userID uuid.UUID) (Progress, error) {
	var p Progress
	if err := r.db.QueryRowContext(ctx, rankedModules+
		`SELECT (SELECT count(*) FROM mods),
		        (SELECT count(*) FROM mods WHERE passed),
		        (SELECT count(*) FROM (SELECT unit_id FROM mods WHERE unit_id IS NOT NULL GROUP BY unit_id) t),
		        (SELECT count(*) FROM (SELECT unit_id FROM mods WHERE unit_id IS NOT NULL
		                               GROUP BY unit_id HAVING bool_and(passed)) t)`, userID).
		Scan(&p.TotalModules, &p.PassedModules, &p.TotalUnits, &p.PassedUnits); err != nil {
		return Progress{}, fmt.Errorf("select progress: %w", err)
	}
	if p.TotalModules > 0 {
		p.ProgressPercent = p.PassedModules * 100 / p.TotalModules
	}
	return p, nil
}
