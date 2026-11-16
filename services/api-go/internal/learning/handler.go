package learning

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
	"microinvest/api/internal/httpx"
	"microinvest/api/internal/repository"
)

// Handler — HTTP-обработчики /api/v1/learning/*.
type Handler struct {
	repo *Repository
	svc  *Service
}

// NewHandler создаёт обработчик.
func NewHandler(repo *Repository, svc *Service) *Handler { return &Handler{repo: repo, svc: svc} }

// ListModules — GET /api/v1/learning/modules.
func (h *Handler) ListModules(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, err := httpx.ParsePage(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ms, err := h.repo.ListModules(r.Context(), uid, page.Limit+1, page.Offset)
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewPageResponse(page, ms))
}

// GetModule — GET /api/v1/learning/modules/{id}.
func (h *Handler) GetModule(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	id, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	m, err := h.repo.GetModule(r.Context(), uid, id)
	if errors.Is(err, repository.ErrNotFound) {
		httpx.WriteError(w, r, apperr.NotFound())
		return
	}
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, m)
}

type attemptRequest struct {
	Answers *[]struct {
		QuestionID *string `json:"question_id"`
		OptionID   *string `json:"option_id"`
	} `json:"answers"`
}

type earnedResponse struct {
	Code        string `json:"code"`
	Title       string `json:"title"`
	Description string `json:"description"`
	EarnedAt    string `json:"earned_at"`
}

type attemptResponse struct {
	AttemptID       string           `json:"attempt_id"`
	ModuleID        string           `json:"module_id"`
	Score           int              `json:"score"`
	Total           int              `json:"total"`
	Passed          bool             `json:"passed"`
	CreatedAt       string           `json:"created_at"`
	NewAchievements []earnedResponse `json:"new_achievements"`
	Results         []QuestionResult `json:"results"`
}

// CreateAttempt — POST /api/v1/learning/modules/{id}/attempts (идемпотентно по Idempotency-Key).
// Новая попытка → 201; повтор с тем же ключом и ответами → 200 с прежним результатом; иначе 409.
func (h *Handler) CreateAttempt(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	key, err := httpx.IdempotencyKey(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	moduleID, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req attemptRequest
	if err := httpx.DecodeStrict(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	answers, err := req.parse()
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := h.svc.Submit(r.Context(), uid, moduleID, key, answers)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	status := http.StatusOK
	if res.Created {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, toAttemptResponse(res))
}

func (req attemptRequest) parse() ([]Answer, error) {
	if req.Answers == nil || len(*req.Answers) == 0 {
		return nil, apperr.ValidationMsg("answers", "Ответьте на все вопросы теста")
	}
	if len(*req.Answers) > MaxAnswers {
		return nil, apperr.ValidationMsg("answers", "Слишком много ответов")
	}
	out := make([]Answer, 0, len(*req.Answers))
	for i, a := range *req.Answers {
		q, err := parseUUID(a.QuestionID)
		if err != nil {
			return nil, apperr.Validation(fmt.Sprintf("answers[%d].question_id", i))
		}
		o, err := parseUUID(a.OptionID)
		if err != nil {
			return nil, apperr.Validation(fmt.Sprintf("answers[%d].option_id", i))
		}
		out = append(out, Answer{QuestionID: q, OptionID: o})
	}
	return out, nil
}

func parseUUID(s *string) (uuid.UUID, error) {
	if s == nil || len(*s) != 36 {
		return uuid.Nil, errors.New("invalid uuid")
	}
	return uuid.Parse(*s)
}

func toAttemptResponse(res AttemptResult) attemptResponse {
	earned := make([]earnedResponse, 0, len(res.NewAchievements))
	for _, a := range res.NewAchievements {
		earned = append(earned, earnedResponse{Code: a.Code, Title: a.Title, Description: a.Description, EarnedAt: httpx.Timestamp(a.EarnedAt)})
	}
	return attemptResponse{
		AttemptID:       res.AttemptID.String(),
		ModuleID:        res.ModuleID.String(),
		Score:           res.Score,
		Total:           res.Total,
		Passed:          res.Passed,
		CreatedAt:       httpx.Timestamp(res.CreatedAt),
		NewAchievements: earned,
		Results:         nonNilResults(res.Results),
	}
}

func nonNilResults(r []QuestionResult) []QuestionResult {
	if r == nil {
		return []QuestionResult{}
	}
	return r
}

// Course — GET /api/v1/learning/course.
func (h *Handler) Course(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var courseID *uuid.UUID
	if vals, ok := r.URL.Query()["course_id"]; ok {
		id, err := uuid.Parse(vals[0])
		if len(vals) != 1 || err != nil || len(vals[0]) != 36 {
			httpx.WriteError(w, r, apperr.Validation("course_id"))
			return
		}
		courseID = &id
	}
	c, err := h.repo.Course(r.Context(), uid, courseID)
	if errors.Is(err, repository.ErrNotFound) {
		httpx.WriteError(w, r, apperr.NotFound())
		return
	}
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, c)
}

// Courses — GET /api/v1/learning/courses (E5).
func (h *Handler) Courses(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, err := httpx.ParsePage(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cs, err := h.repo.Courses(r.Context(), uid, page.Limit+1, page.Offset)
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewPageResponse(page, cs))
}

// Progress — GET /api/v1/learning/progress.
func (h *Handler) Progress(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.AuthUserID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	p, err := h.repo.Progress(r.Context(), uid)
	if err != nil {
		httpx.WriteError(w, r, apperr.Internal(err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}
