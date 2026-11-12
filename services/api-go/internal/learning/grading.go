package learning

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"

	"microinvest/api/internal/apperr"
)

// MaxAnswers — предел элементов answers в запросе (AttemptRequest.maxItems, §6.1).
const MaxAnswers = 50

// Answer — выбранный вариант для вопроса.
type Answer struct {
	QuestionID uuid.UUID
	OptionID   uuid.UUID
}

// gradingOption — внутренняя запись ключа ответов. Тип не экспортируется и не имеет
// json-тегов: он никогда не сериализуется в ответы API.
type gradingOption struct {
	questionID uuid.UUID
	isCorrect  bool
}

// gradingQuestion — внутренняя запись вопроса: верный вариант и пояснение (секрет до сдачи).
type gradingQuestion struct {
	correct     uuid.UUID
	explanation string
}

// answerKey — ключ оценки модуля, загружается только сервером.
type answerKey struct {
	questions map[uuid.UUID]*gradingQuestion
	options   map[uuid.UUID]gradingOption
	order     *[]uuid.UUID // вопросы в порядке добавления (display_order)
}

func newAnswerKey() answerKey {
	return answerKey{questions: map[uuid.UUID]*gradingQuestion{}, options: map[uuid.UUID]gradingOption{}, order: &[]uuid.UUID{}}
}

func (k answerKey) add(questionID, optionID uuid.UUID, isCorrect bool) {
	q, ok := k.questions[questionID]
	if !ok {
		q = &gradingQuestion{}
		k.questions[questionID] = q
		*k.order = append(*k.order, questionID)
	}
	if isCorrect {
		q.correct = optionID
	}
	k.options[optionID] = gradingOption{questionID: questionID, isCorrect: isCorrect}
}

func (k answerKey) explain(questionID uuid.UUID, text string) {
	if q, ok := k.questions[questionID]; ok {
		q.explanation = text
	}
}

// QuestionResult — разбор одного вопроса уже отправленной попытки (QuestionResult в OpenAPI).
// Только здесь правильный вариант и пояснение покидают сервер.
type QuestionResult struct {
	QuestionID       string `json:"question_id"`
	SelectedOptionID string `json:"selected_option_id"`
	Correct          bool   `json:"correct"`
	CorrectOptionID  string `json:"correct_option_id"`
	Explanation      string `json:"explanation"`
}

// results — разбор ответов в порядке вопросов модуля. Вызывается только для ответов,
// прошедших grade (по одному ответу на каждый вопрос).
func (k answerKey) results(answers []Answer) []QuestionResult {
	selected := make(map[uuid.UUID]uuid.UUID, len(answers))
	for _, a := range answers {
		selected[a.QuestionID] = a.OptionID
	}
	out := make([]QuestionResult, 0, len(*k.order))
	for _, qid := range *k.order {
		q := k.questions[qid]
		sel := selected[qid]
		out = append(out, QuestionResult{
			QuestionID:       qid.String(),
			SelectedOptionID: sel.String(),
			Correct:          sel == q.correct,
			CorrectOptionID:  q.correct.String(),
			Explanation:      q.explanation,
		})
	}
	return out
}

// grade проверяет ответы и считает score. Правила (§6.6): ответ на каждый вопрос модуля
// ровно один, вопрос принадлежит модулю, вариант принадлежит своему вопросу.
// Нарушение — 422 с указанием элемента; о правильности ответа ошибка ничего не сообщает.
func (k answerKey) grade(answers []Answer) (score, total int, err error) {
	total = len(k.questions)
	if total == 0 {
		return 0, 0, fmt.Errorf("module has no questions")
	}
	seen := make(map[uuid.UUID]bool, len(answers))
	for i, a := range answers {
		if _, ok := k.questions[a.QuestionID]; !ok || seen[a.QuestionID] {
			return 0, 0, apperr.ValidationMsg(fmt.Sprintf("answers[%d].question_id", i),
				"Вопрос не относится к модулю или указан повторно")
		}
		seen[a.QuestionID] = true
		opt, ok := k.options[a.OptionID]
		if !ok || opt.questionID != a.QuestionID {
			return 0, 0, apperr.ValidationMsg(fmt.Sprintf("answers[%d].option_id", i),
				"Вариант ответа не относится к этому вопросу")
		}
		if opt.isCorrect {
			score++
		}
	}
	if len(answers) != total {
		return 0, 0, apperr.ValidationMsg("answers", "Ответьте на все вопросы теста")
	}
	return score, total, nil
}

// isPassed — целочисленное правило порога (§5.7): score*100 >= total*passPercent.
func isPassed(score, total, passPercent int) bool { return score*100 >= total*passPercent }

// attemptHash — SHA-256 нормализованного payload попытки: версия, user_id, module_id и пары
// "question_id:option_id", отсортированные по question_id (порядок в JSON не влияет).
// Idempotency-Key в хэш не входит.
func attemptHash(userID, moduleID uuid.UUID, answers []Answer) string {
	pairs := make([]string, 0, len(answers))
	for _, a := range answers {
		pairs = append(pairs, a.QuestionID.String()+":"+a.OptionID.String())
	}
	sort.Strings(pairs) // question_id — префикс фиксированной длины, сортировка по нему
	canon := "v1\n" + userID.String() + "\n" + moduleID.String() + "\n" + strings.Join(pairs, "\n")
	sum := sha256.Sum256([]byte(canon))
	return hex.EncodeToString(sum[:])
}
