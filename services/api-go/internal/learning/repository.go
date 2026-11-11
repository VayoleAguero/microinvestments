package learning

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"microinvest/api/internal/repository"
)

// Repository — SQL учебных модулей. Публичные запросы не выбирают quiz_options.is_correct.
type Repository struct {
	db *sql.DB
}

// NewRepository создаёт репозиторий.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// passedExpr — пройден ли модуль m пользователем $1 (хотя бы одна успешная попытка).
const passedExpr = `EXISTS (SELECT 1 FROM quiz_attempts a WHERE a.user_id = $1 AND a.module_id = m.id AND a.passed)`

// ListModules — опубликованные модули по display_order со статусом пользователя.
func (r *Repository) ListModules(ctx context.Context, userID uuid.UUID, limit, offset int) ([]ModuleSummary, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT m.id, m.slug, m.title, m.display_order, `+passedExpr+`
		 FROM learning_modules m
		 WHERE m.is_published
		 ORDER BY m.display_order
		 LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("select modules: %w", err)
	}
	defer rows.Close()
	var out []ModuleSummary
	for rows.Next() {
		var m ModuleSummary
		var id uuid.UUID
		var passed bool
		if err := rows.Scan(&id, &m.Slug, &m.Title, &m.DisplayOrder, &passed); err != nil {
			return nil, fmt.Errorf("scan module: %w", err)
		}
		m.ID, m.Status = id.String(), statusOf(passed)
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate modules: %w", err)
	}
	return out, nil
}

// GetModule — опубликованный модуль с вопросами и вариантами (без правильности).
// Неопубликованный или несуществующий — repository.ErrNotFound.
func (r *Repository) GetModule(ctx context.Context, userID, id uuid.UUID) (ModuleDetail, error) {
	var m ModuleDetail
	var passed bool
	err := r.db.QueryRowContext(ctx,
		`SELECT m.slug, m.title, m.body, m.display_order, `+passedExpr+`
		 FROM learning_modules m
		 WHERE m.id = $2 AND m.is_published`, userID, id).
		Scan(&m.Slug, &m.Title, &m.Body, &m.DisplayOrder, &passed)
	if errors.Is(err, sql.ErrNoRows) {
		return ModuleDetail{}, repository.ErrNotFound
	}
	if err != nil {
		return ModuleDetail{}, fmt.Errorf("select module: %w", err)
	}
	m.ID, m.Status = id.String(), statusOf(passed)

	// Один запрос: вопросы и их варианты по порядку. is_correct сознательно не выбирается.
	rows, err := r.db.QueryContext(ctx,
		`SELECT q.id, q.prompt, q.display_order, o.id, o.label
		 FROM quiz_questions q
		 JOIN quiz_options o ON o.question_id = q.id
		 WHERE q.module_id = $1
		 ORDER BY q.display_order, o.display_order`, id)
	if err != nil {
		return ModuleDetail{}, fmt.Errorf("select questions: %w", err)
	}
	defer rows.Close()
	m.Questions = []PublicQuestion{}
	for rows.Next() {
		var qid, oid uuid.UUID
		var prompt, label string
		var order int
		if err := rows.Scan(&qid, &prompt, &order, &oid, &label); err != nil {
			return ModuleDetail{}, fmt.Errorf("scan question: %w", err)
		}
		if n := len(m.Questions); n == 0 || m.Questions[n-1].ID != qid.String() {
			m.Questions = append(m.Questions, PublicQuestion{ID: qid.String(), Prompt: prompt, DisplayOrder: order, Options: []PublicOption{}})
		}
		q := &m.Questions[len(m.Questions)-1]
		q.Options = append(q.Options, PublicOption{ID: oid.String(), Label: label})
	}
	if err := rows.Err(); err != nil {
		return ModuleDetail{}, fmt.Errorf("iterate questions: %w", err)
	}
	return m, nil
}

// Progress — число опубликованных модулей и пройденных пользователем.
// progress_percent = passed*100/total (целочисленно, 0 при total=0).
func (r *Repository) Progress(ctx context.Context, userID uuid.UUID) (Progress, error) {
	var p Progress
	if err := r.db.QueryRowContext(ctx,
		`SELECT count(*), count(*) FILTER (WHERE `+passedExpr+`)
		 FROM learning_modules m WHERE m.is_published`, userID).Scan(&p.TotalModules, &p.PassedModules); err != nil {
		return Progress{}, fmt.Errorf("select progress: %w", err)
	}
	if p.TotalModules > 0 {
		p.ProgressPercent = p.PassedModules * 100 / p.TotalModules
	}
	return p, nil
}
