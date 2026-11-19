package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const repoRoot = "../../../.."

// Сгенерированные файлы в репозитории совпадают с результатом генератора: контент правят
// только в db/content/course/*.json, затем `go run ./cmd/coursegen`.
func TestGeneratedFilesUpToDate(t *testing.T) {
	c, err := Load(filepath.Join(repoRoot, contentDir))
	if err != nil {
		t.Fatal(err)
	}
	for rel, want := range Render(c) {
		got, err := os.ReadFile(filepath.Join(repoRoot, rel))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s устарел — запустите `go run ./cmd/coursegen` в services/api-go", rel)
		}
	}
}

func TestCourseShape(t *testing.T) {
	c, err := Load(filepath.Join(repoRoot, contentDir))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Courses) != 3 || len(c.Units) != 12 || c.lessonCount() != 45 {
		t.Fatalf("курсов %d, разделов %d, уроков %d; ожидалось 3, 12 и 45", len(c.Courses), len(c.Units), c.lessonCount())
	}
	perCourse := map[string]int{}
	for _, u := range c.Units {
		perCourse[u.Course] += len(u.Lessons)
	}
	if perCourse["financial-literacy"] != 17 || perCourse["investing-masters"] != 16 || perCourse["investing-practice"] != 12 {
		t.Fatalf("уроков по курсам: %v", perCourse)
	}
	// Модули первой версии seed сохраняют идентификаторы и тексты первых трёх вопросов.
	legacy := map[int]string{1: "regular-contributions", 2: "risk-and-return", 3: "diversification-and-horizon"}
	for _, u := range c.Units {
		for _, l := range u.Lessons {
			if slug, ok := legacy[l.Module]; ok && slug != l.Slug {
				t.Errorf("модуль %d: slug %q, ожидался %q", l.Module, l.Slug, slug)
			}
		}
	}
	// Первый урок курса — новый вводный, не модуль 1.
	if first := c.Units[0].Lessons[0]; first.order != 1 || first.Module == 1 {
		t.Errorf("первый урок: %+v", first.Slug)
	}
}

func TestIDs(t *testing.T) {
	cases := map[string]string{
		moduleID(1):        "10000000-0000-4000-8000-000000000001",
		questionID(1, 1):   "20000000-0000-4000-8000-000000000011",
		optionID(1, 1, 2):  "30000000-0000-4000-8000-000000000112",
		questionID(17, 5):  "20000000-0000-4000-8000-000000000175",
		optionID(17, 5, 4): "30000000-0000-4000-8000-000000001754",
		cardID(3, 2):       "50000000-0000-4000-8000-000000000032",
		unitID(5):          "40000000-0000-4000-8000-000000000005",
		courseID(2):        "60000000-0000-4000-8000-000000000002",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestSQLString(t *testing.T) {
	if got := sqlString("it's"); got != "'it''s'" {
		t.Errorf("quote: %s", got)
	}
	if got := sqlString("a\nb\\c"); got != `E'a\nb\\c'` {
		t.Errorf("escape: %s", got)
	}
}

func TestValidateRejectsBadContent(t *testing.T) {
	c, err := Load(filepath.Join(repoRoot, contentDir))
	if err != nil {
		t.Fatal(err)
	}
	bad := c
	bad.Units = append([]unit(nil), c.Units...)
	lessons := append([]lesson(nil), bad.Units[0].Lessons...)
	l := lessons[0]
	l.Questions = append([]question(nil), l.Questions...)
	l.Questions[0].Correct = 9
	l.Cards = l.Cards[:2]
	l.Summary = "Купите акции прямо сейчас"
	lessons[0] = l
	bad.Units[0].Lessons = lessons
	err = bad.validate()
	if err == nil || !strings.Contains(err.Error(), "correct вне диапазона") || !strings.Contains(err.Error(), "карточек 2") ||
		!strings.Contains(err.Error(), "запрещённое слово \"купите\"") {
		t.Fatalf("ожидались ошибки проверки, получено: %v", err)
	}
}

// E5: несколько курсов — неизвестный курс, разделы курса вразбивку и курс без достижения
// за прохождение отклоняются.
func TestValidateCourses(t *testing.T) {
	c, err := Load(filepath.Join(repoRoot, contentDir))
	if err != nil {
		t.Fatal(err)
	}
	bad := c
	bad.Units = append([]unit(nil), c.Units...)
	bad.Units[0].Course = "no-such-course"
	bad.Courses = append([]course(nil), c.Courses...)
	bad.Courses = append(bad.Courses, course{Slug: "extra", Title: "t", Description: "d", CompletionAchievement: "NO_SUCH", order: len(c.Courses) + 1})
	err = bad.validate()
	for _, want := range []string{"неизвестный курс", `курс "extra": нет разделов`, `нет достижения "NO_SUCH"`} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ожидалась ошибка %q, получено: %v", want, err)
		}
	}

	// Разделы второго курса между разделами первого.
	if len(c.Courses) > 1 && len(c.Units) > 2 {
		mixed := c
		mixed.Units = append([]unit(nil), c.Units...)
		mixed.Units[1].Course = c.Courses[1].Slug
		if err := mixed.validate(); err == nil || !strings.Contains(err.Error(), "должны идти подряд") {
			t.Errorf("ожидалась ошибка порядка разделов, получено: %v", err)
		}
	}
}
