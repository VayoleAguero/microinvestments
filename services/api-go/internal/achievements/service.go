// Package achievements — награды только за обучение (мастер-план §5.8, §21 п.4):
// выдаются в транзакции успешной попытки теста, каждое не чаще одного раза на пользователя.
// Ни за просмотр уроков, ни за взносы, ни за «серии» наград нет.
package achievements

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/learning"
)

// Коды достижений (achievement_definitions, seed).
const (
	FirstLessonPassed  = "FIRST_LESSON_PASSED"
	ThreeLessonsPassed = "THREE_LESSONS_PASSED"
)

// rules — порог числа уникальных пройденных опубликованных модулей для каждого кода.
var rules = []struct {
	code    string
	minimum int
}{
	{FirstLessonPassed, 1},
	{ThreeLessonsPassed, 3},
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

// AwardForLessons выдаёт ещё не полученные достижения по числу пройденных модулей.
// Вызывается внутри транзакции попытки, после блокировки строки пользователя, поэтому
// подсчёт видит все предыдущие сдачи этого пользователя. RETURNING ON CONFLICT DO NOTHING
// возвращает только новые записи — они и есть new_achievements.
func (s *Service) AwardForLessons(ctx context.Context, tx *sql.Tx, userID, attemptID uuid.UUID) ([]learning.Award, error) {
	var passed int
	if err := tx.QueryRowContext(ctx,
		`SELECT count(DISTINCT a.module_id)
		 FROM quiz_attempts a JOIN learning_modules m ON m.id = a.module_id
		 WHERE a.user_id = $1 AND a.passed AND m.is_published`, userID).Scan(&passed); err != nil {
		return nil, fmt.Errorf("count passed modules: %w", err)
	}
	out := []learning.Award{}
	for _, rule := range rules {
		if passed < rule.minimum {
			continue
		}
		var a learning.Award
		err := tx.QueryRowContext(ctx,
			`WITH ins AS (
			   INSERT INTO user_achievements (user_id, achievement_code, source_attempt_id)
			   VALUES ($1, $2, $3)
			   ON CONFLICT (user_id, achievement_code) DO NOTHING
			   RETURNING achievement_code, earned_at)
			 SELECT d.code, d.title, d.description, ins.earned_at
			 FROM ins JOIN achievement_definitions d ON d.code = ins.achievement_code`,
			userID, rule.code, attemptID).Scan(&a.Code, &a.Title, &a.Description, &a.EarnedAt)
		if err == sql.ErrNoRows {
			continue // уже было выдано раньше
		}
		if err != nil {
			return nil, fmt.Errorf("award %s: %w", rule.code, err)
		}
		out = append(out, a)
	}
	return out, nil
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
