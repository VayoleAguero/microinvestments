// Package achievements — награды только за обучение (мастер-план §5.8, §21 п.4):
// выдаются в транзакции успешной попытки теста, каждое не чаще одного раза на пользователя.
// Ни за просмотр уроков, ни за взносы наград нет.
package achievements

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/learning"
)

// Коды достижений (achievement_definitions, seed). Достижения за разделы — UNIT_COMPLETED_<SLUG>
// (UnitCode), их набор задаёт контент курса.
const (
	FirstLessonPassed  = "FIRST_LESSON_PASSED"
	ThreeLessonsPassed = "THREE_LESSONS_PASSED"
	HalfCourse         = "HALF_COURSE"
	// CourseCompleted — достижение за курс «Финансовая грамотность»; код достижения за курс
	// задаёт learning_courses.completion_achievement_code (E5).
	CourseCompleted = "COURSE_COMPLETED"
)

// rules — порог числа уникальных пройденных опубликованных модулей для каждого кода.
var rules = []struct {
	code    string
	minimum int
}{
	{FirstLessonPassed, 1},
	{ThreeLessonsPassed, 3},
	{HalfCourse, 9},
}

// UnitCode — код достижения за раздел: UNIT_COMPLETED_ + slug в верхнем регистре, «-» → «_»
// (то же правило в cmd/coursegen и db/scripts/assert_seed.sql).
func UnitCode(slug string) string {
	return "UNIT_COMPLETED_" + strings.ToUpper(strings.ReplaceAll(slug, "-", "_"))
}

// Achievement — элемент справочника со статусом пользователя.
type Achievement struct {
	Code        string
	Title       string
	Description string
	EarnedAt    *time.Time
}

// Service выдаёт и читает достижения.
type Service struct {
	db *sql.DB
}

// NewService создаёт сервис.
func NewService(db *sql.DB) *Service { return &Service{db: db} }

var _ learning.Awarder = (*Service)(nil)

// AwardForLessons выдаёт ещё не полученные достижения за обучение: по числу пройденных
// модулей, за полностью пройденные разделы и за весь курс. Вызывается внутри транзакции
// попытки после блокировки строки пользователя, поэтому подсчёт видит все предыдущие сдачи
// этого пользователя (в том числе параллельные сдачи последних уроков раздела).
// INSERT … ON CONFLICT DO NOTHING RETURNING возвращает только новые записи — это и есть
// new_achievements; порядок — по code, как у BySourceAttempt при повторе.
func (s *Service) AwardForLessons(ctx context.Context, tx *sql.Tx, userID, attemptID uuid.UUID) ([]learning.Award, error) {
	codes, err := eligible(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	out := []learning.Award{}
	for _, code := range codes {
		var a learning.Award
		err := tx.QueryRowContext(ctx,
			`WITH ins AS (
			   INSERT INTO user_achievements (user_id, achievement_code, source_attempt_id)
			   SELECT $1, d.code, $3 FROM achievement_definitions d WHERE d.code = $2
			   ON CONFLICT (user_id, achievement_code) DO NOTHING
			   RETURNING achievement_code, earned_at)
			 SELECT d.code, d.title, d.description, ins.earned_at
			 FROM ins JOIN achievement_definitions d ON d.code = ins.achievement_code`,
			userID, code, attemptID).Scan(&a.Code, &a.Title, &a.Description, &a.EarnedAt)
		if err == sql.ErrNoRows {
			continue // уже выдано раньше или нет в справочнике
		}
		if err != nil {
			return nil, fmt.Errorf("award %s: %w", code, err)
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

// eligible — коды, на которые пользователь имеет право сейчас (без учёта уже выданных).
func eligible(ctx context.Context, tx *sql.Tx, userID uuid.UUID) ([]string, error) {
	const mods = `WITH mods AS (
		SELECT m.id, m.unit_id,
		       EXISTS (SELECT 1 FROM quiz_attempts a
		               WHERE a.user_id = $1 AND a.module_id = m.id AND a.passed) AS passed
		FROM learning_modules m WHERE m.is_published)
	`
	var passed int
	if err := tx.QueryRowContext(ctx, mods+`SELECT count(*) FILTER (WHERE passed) FROM mods`, userID).
		Scan(&passed); err != nil {
		return nil, fmt.Errorf("count passed modules: %w", err)
	}
	var codes []string
	for _, rule := range rules {
		if passed >= rule.minimum {
			codes = append(codes, rule.code)
		}
	}
	// За курс — его completion_achievement_code, когда пройдены все опубликованные модули курса (E5).
	courses, err := tx.QueryContext(ctx, mods+
		`SELECT c.completion_achievement_code
		 FROM learning_courses c
		 JOIN learning_units u ON u.course_id = c.id
		 JOIN mods ON mods.unit_id = u.id
		 WHERE c.completion_achievement_code IS NOT NULL
		 GROUP BY c.id, c.completion_achievement_code, c.display_order HAVING bool_and(mods.passed)
		 ORDER BY c.display_order`, userID)
	if err != nil {
		return nil, fmt.Errorf("select completed courses: %w", err)
	}
	for courses.Next() {
		var code string
		if err := courses.Scan(&code); err != nil {
			courses.Close()
			return nil, fmt.Errorf("scan course: %w", err)
		}
		codes = append(codes, code)
	}
	if err := courses.Close(); err != nil {
		return nil, fmt.Errorf("close courses: %w", err)
	}
	if err := courses.Err(); err != nil {
		return nil, fmt.Errorf("iterate courses: %w", err)
	}
	rows, err := tx.QueryContext(ctx, mods+
		`SELECT u.slug FROM learning_units u JOIN mods ON mods.unit_id = u.id
		 GROUP BY u.id, u.slug, u.display_order HAVING bool_and(mods.passed)
		 ORDER BY u.display_order`, userID)
	if err != nil {
		return nil, fmt.Errorf("select completed units: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			return nil, fmt.Errorf("scan unit: %w", err)
		}
		codes = append(codes, UnitCode(slug))
	}
	return codes, rows.Err()
}

// BySourceAttempt — достижения, выданные попыткой attemptID (для идемпотентного повтора).
func (s *Service) BySourceAttempt(ctx context.Context, tx *sql.Tx, attemptID uuid.UUID) ([]learning.Award, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT d.code, d.title, d.description, ua.earned_at
		 FROM user_achievements ua JOIN achievement_definitions d ON d.code = ua.achievement_code
		 WHERE ua.source_attempt_id = $1
		 ORDER BY d.code`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("select awards by attempt: %w", err)
	}
	defer rows.Close()
	out := []learning.Award{}
	for rows.Next() {
		var a learning.Award
		if err := rows.Scan(&a.Code, &a.Title, &a.Description, &a.EarnedAt); err != nil {
			return nil, fmt.Errorf("scan award: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// List — справочник достижений по code со статусом пользователя userID.
func (s *Service) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Achievement, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT d.code, d.title, d.description, ua.earned_at
		 FROM achievement_definitions d
		 LEFT JOIN user_achievements ua ON ua.achievement_code = d.code AND ua.user_id = $1
		 ORDER BY d.code
		 LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("select achievements: %w", err)
	}
	defer rows.Close()
	var out []Achievement
	for rows.Next() {
		var a Achievement
		var earned sql.NullTime
		if err := rows.Scan(&a.Code, &a.Title, &a.Description, &earned); err != nil {
			return nil, fmt.Errorf("scan achievement: %w", err)
		}
		if earned.Valid {
			t := earned.Time
			a.EarnedAt = &t
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
