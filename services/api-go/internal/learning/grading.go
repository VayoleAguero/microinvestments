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

// answerKey — ключ оценки модуля, загружается только сервером.
type answerKey struct {
	questions map[uuid.UUID]bool
	options   map[uuid.UUID]gradingOption
}

func newAnswerKey() answerKey {
	return answerKey{questions: map[uuid.UUID]bool{}, options: map[uuid.UUID]gradingOption{}}
}

func (k answerKey) add(questionID, optionID uuid.UUID, isCorrect bool) {
	k.questions[questionID] = true
	k.options[optionID] = gradingOption{questionID: questionID, isCorrect: isCorrect}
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
		if !k.questions[a.QuestionID] || seen[a.QuestionID] {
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
