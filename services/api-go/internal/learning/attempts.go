package learning

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"microinvest/api/internal/repository"
)

// Award — достижение, выданное попыткой (EarnedAchievement в OpenAPI).
type Award struct {
	Code        string
	Title       string
	Description string
	EarnedAt    time.Time
}

// Awarder выдаёт достижения за обучение внутри транзакции попытки (реализация — internal/achievements).
type Awarder interface {
	// AwardForLessons выдаёт ещё не полученные достижения по числу пройденных модулей
	// и возвращает только новые, помечая их source_attempt_id = attemptID.
	AwardForLessons(ctx context.Context, tx *sql.Tx, userID, attemptID uuid.UUID) ([]Award, error)
	// BySourceAttempt — достижения, ранее выданные попыткой (для идемпотентного повтора).
	BySourceAttempt(ctx context.Context, tx *sql.Tx, attemptID uuid.UUID) ([]Award, error)
}

// ErrIdempotencyConflict — ключ уже связан с попыткой с другими ответами или модулем.
var ErrIdempotencyConflict = errors.New("idempotency key reused with different attempt")

// ErrUserGone — пользователь токена не найден (удалён).
var ErrUserGone = errors.New("user not found")

// AttemptRow — проверенная и оценённая попытка для записи.
type AttemptRow struct {
	UserID         uuid.UUID
	ModuleID       uuid.UUID
	Answers        []Answer
	Score, Total   int
	Passed         bool
	IdempotencyKey uuid.UUID
	RequestHash    string
}

// AttemptResult — сохранённая попытка и выданные ею достижения.
type AttemptResult struct {
	AttemptID       uuid.UUID
	ModuleID        uuid.UUID
	Score, Total    int
	Passed          bool
	CreatedAt       time.Time
	NewAchievements []Award
	Created         bool
	// Results — разбор ответов; заполняет Service.Submit из ключа и ответов запроса
	// (при идемпотентном повторе ответы совпадают с сохранёнными — это проверено хэшем).
	Results []QuestionResult
}

// AttemptExists — есть ли у пользователя попытка с этим Idempotency-Key (для повтора
// попытки, сохранённой до того, как модуль стал бы считаться заблокированным).
func (r *Repository) AttemptExists(ctx context.Context, userID, key uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM quiz_attempts WHERE user_id = $1 AND idempotency_key = $2)`,
		userID, key).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("select attempt by key: %w", err)
	}
	return exists, nil
}

// LoadKey загружает ключ оценки опубликованного модуля; иначе repository.ErrNotFound.
func (r *Repository) LoadKey(ctx context.Context, moduleID uuid.UUID) (answerKey, error) {
	var published bool
	err := r.db.QueryRowContext(ctx, `SELECT is_published FROM learning_modules WHERE id = $1`, moduleID).Scan(&published)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !published) {
		return answerKey{}, repository.ErrNotFound
	}
	if err != nil {
		return answerKey{}, fmt.Errorf("select module: %w", err)
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT o.question_id, o.id, o.is_correct, q.explanation
		 FROM quiz_options o JOIN quiz_questions q ON q.id = o.question_id
		 WHERE q.module_id = $1
		 ORDER BY q.display_order, o.display_order`, moduleID)
	if err != nil {
		return answerKey{}, fmt.Errorf("select answer key: %w", err)
	}
	defer rows.Close()
	key := newAnswerKey()
	for rows.Next() {
		var qid, oid uuid.UUID
		var correct bool
		var explanation string
		if err := rows.Scan(&qid, &oid, &correct, &explanation); err != nil {
			return answerKey{}, fmt.Errorf("scan answer key: %w", err)
		}
		key.add(qid, oid, correct)
		key.explain(qid, explanation)
	}
	if err := rows.Err(); err != nil {
		return answerKey{}, fmt.Errorf("iterate answer key: %w", err)
	}
	return key, nil
}

// RecordAttempt идемпотентно сохраняет попытку (§6.6, §0.1 п.7). Одна транзакция:
//  1. SELECT … FROM users FOR UPDATE — сериализует попытки одного пользователя, чтобы
//     параллельные сдачи разных модулей не потеряли THREE_LESSONS_PASSED;
//  2. INSERT quiz_attempts … ON CONFLICT (user_id, idempotency_key) DO NOTHING;
//     3a. вставлено → ответы, при passed — достижения (только новые);
//     3b. конфликт → прежняя попытка: другой request_hash → ErrIdempotencyConflict,
//     тот же → прежний результат и те же new_achievements (по source_attempt_id).
func (r *Repository) RecordAttempt(ctx context.Context, row AttemptRow, awarder Awarder) (AttemptResult, error) {
	var res AttemptResult
	err := repository.WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var one int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, row.UserID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserGone
		}
		if err != nil {
			return fmt.Errorf("lock user: %w", err)
		}

		err = tx.QueryRowContext(ctx,
			`INSERT INTO quiz_attempts (user_id, module_id, score, total, passed, idempotency_key, request_hash)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 ON CONFLICT (user_id, idempotency_key) DO NOTHING
			 RETURNING id, created_at`,
			row.UserID, row.ModuleID, row.Score, row.Total, row.Passed, row.IdempotencyKey, row.RequestHash,
		).Scan(&res.AttemptID, &res.CreatedAt)
		switch {
		case err == nil:
			res.Created = true
			res.ModuleID, res.Score, res.Total, res.Passed = row.ModuleID, row.Score, row.Total, row.Passed
			for _, a := range row.Answers {
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO quiz_attempt_answers (attempt_id, question_id, option_id) VALUES ($1, $2, $3)`,
					res.AttemptID, a.QuestionID, a.OptionID); err != nil {
					return fmt.Errorf("insert attempt answer: %w", err)
				}
			}
			if row.Passed && awarder != nil {
				if res.NewAchievements, err = awarder.AwardForLessons(ctx, tx, row.UserID, res.AttemptID); err != nil {
					return err
				}
			}
		case errors.Is(err, sql.ErrNoRows):
			var storedHash string
			if err := tx.QueryRowContext(ctx,
				`SELECT id, module_id, score, total, passed, created_at, request_hash
				 FROM quiz_attempts WHERE user_id = $1 AND idempotency_key = $2`,
				row.UserID, row.IdempotencyKey,
			).Scan(&res.AttemptID, &res.ModuleID, &res.Score, &res.Total, &res.Passed, &res.CreatedAt, &storedHash); err != nil {
				return fmt.Errorf("select existing attempt: %w", err)
			}
			if storedHash != row.RequestHash {
				return ErrIdempotencyConflict
			}
			if awarder != nil {
				if res.NewAchievements, err = awarder.BySourceAttempt(ctx, tx, res.AttemptID); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("insert attempt: %w", err)
		}
		return nil
	})
	if err != nil {
		return AttemptResult{}, err
	}
	if res.NewAchievements == nil {
		res.NewAchievements = []Award{}
	}
	return res, nil
}
