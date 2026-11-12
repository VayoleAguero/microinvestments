//go:build e2e

package e2e

import "testing"

// E2: серия дней после сдачи урока — 1 и «сегодня выполнено»; повтор по ключу не меняет её;
// неуспешная попытка день не засчитывает; пояс меняется через PATCH /me (tzdata в образе).
func TestE2_StreakAfterLesson(t *testing.T) {
	u := register(t)
	st := u.do(t, "GET", "/api/v1/learning/streak", nil, "")
	expect(t, st, 200, "стрик нового пользователя")
	if b := st.JSON(t); b["current_streak"] != float64(0) || b["today_completed"] != false || len(b["week"].([]any)) != 7 {
		t.Fatalf("новый пользователь: %s", st.Body)
	}

	bad := answers(module1)
	first := bad["answers"].([]map[string]string)[0]
	first["option_id"] = wrong[module1][first["question_id"]]
	for _, a := range bad["answers"].([]map[string]string)[1:3] {
		a["option_id"] = wrong[module1][a["question_id"]]
	}
	r := u.do(t, "POST", "/api/v1/learning/modules/"+module1+"/attempts", bad, newKey())
	expect(t, r, 201, "неуспешная попытка")
	if s := r.JSON(t)["streak"].(map[string]any); r.JSON(t)["passed"] != false || s["current_streak"] != float64(0) || s["extended_today"] != false {
		t.Fatalf("FAIL засчитал день: %s", r.Body)
	}

	key := newKey()
	r = u.do(t, "POST", "/api/v1/learning/modules/"+module1+"/attempts", answers(module1), key)
	expect(t, r, 201, "урок")
	if s := r.JSON(t)["streak"].(map[string]any); s["current_streak"] != float64(1) || s["extended_today"] != true {
		t.Fatalf("streak попытки: %s", r.Body)
	}
	again := u.do(t, "POST", "/api/v1/learning/modules/"+module1+"/attempts", answers(module1), key)
	expect(t, again, 200, "повтор по ключу")
	if s := again.JSON(t)["streak"].(map[string]any); s["current_streak"] != float64(1) || s["extended_today"] != true {
		t.Fatalf("streak повтора: %s", again.Body)
	}
	st = u.do(t, "GET", "/api/v1/learning/streak", nil, "")
	expect(t, st, 200, "стрик")
	if b := st.JSON(t); b["current_streak"] != float64(1) || b["today_completed"] != true || b["longest_streak"] != float64(1) {
		t.Fatalf("стрик после урока: %s", st.Body)
	}
	if c := psql(t, "SELECT count(*) FROM learning_activity_days WHERE user_id='"+u.userID+"'"); c != "1" {
		t.Errorf("дней активности: %s, ожидался 1", c)
	}

	p := u.do(t, "PATCH", "/api/v1/me", map[string]string{"time_zone": "Asia/Vladivostok"}, "")
	expect(t, p, 200, "смена пояса")
	if p.JSON(t)["time_zone"] != "Asia/Vladivostok" {
		t.Fatalf("PATCH /me: %s", p.Body)
	}
	p = u.do(t, "PATCH", "/api/v1/me", map[string]string{"time_zone": "Europe/Moscow"}, "")
	expect(t, p, 429, "вторая смена пояса за сутки")
	if p.ErrCode(t) != "TIME_ZONE_CHANGE_LIMIT" {
		t.Fatalf("429: %s", p.Body)
	}
}
