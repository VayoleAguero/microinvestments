// Package streak — серия дней обучения (доработка E2). День засчитан, если в этот календарный
// день по поясу пользователя (users.time_zone в момент попытки) записана хотя бы одна успешная
// попытка теста. Источник истины — learning_activity_days; текущая серия не хранится, а
// считается запросом, поэтому рассинхронизироваться ей не с чем. Rust не участвует.
package streak

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
	_ "time/tzdata" // база поясов в бинарнике: в distroless-образе её нет

	"github.com/google/uuid"

	"microinvest/api/internal/learning"
)

// DefaultTimeZone — пояс по умолчанию (users.time_zone DEFAULT).
const DefaultTimeZone = "Europe/Moscow"

// currentWindowDays — сколько последних дней читать для текущей серии.
const currentWindowDays = 400

const dateLayout = "2006-01-02"

// Querier — *sql.DB или *sql.Tx.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

var locations sync.Map // имя пояса → *time.Location

// Location — пояс IANA; неизвестное имя → ошибка.
func Location(name string) (*time.Location, error) {
	if l, ok := locations.Load(name); ok {
		return l.(*time.Location), nil
	}
	l, err := time.LoadLocation(name)
	if err != nil {
		return nil, err
	}
	locations.Store(name, l)
	return l, nil
}

// ValidTimeZone — имя пояса IANA, которое можно сохранить пользователю. «Local» и пустое
// имя не принимаются: они зависят от сервера.
func ValidTimeZone(name string) bool {
	if name == "" || name == "Local" || len(name) > 64 {
		return false
	}
	_, err := Location(name)
	return err == nil
}

// civilDate — календарная дата момента at в поясе loc (полночь UTC этой даты).
func civilDate(at time.Time, loc *time.Location) time.Time {
	y, m, d := at.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func userLocation(ctx context.Context, q Querier, userID uuid.UUID) (*time.Location, string, error) {
	var name string
	if err := q.QueryRowContext(ctx, `SELECT time_zone FROM users WHERE id = $1`, userID).Scan(&name); err != nil {
		return nil, "", err
	}
	loc, err := Location(name)
	if err != nil { // в БД попадают только проверенные пояса; на всякий случай — по умолчанию
		loc, _ = Location(DefaultTimeZone)
		name = DefaultTimeZone
	}
	return loc, name, nil
}

// days — засчитанные дни пользователя в (to-window, to], по убыванию.
func days(ctx context.Context, q Querier, userID uuid.UUID, to time.Time, window int) ([]time.Time, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT activity_date FROM learning_activity_days
		 WHERE user_id = $1 AND activity_date <= $2::date AND activity_date > $2::date - $3::int
		 ORDER BY activity_date DESC`, userID, to.Format(dateLayout), window)
	if err != nil {
		return nil, fmt.Errorf("select activity days: %w", err)
	}
	defer rows.Close()
	var out []time.Time
	for rows.Next() {
		var d time.Time
		if err := rows.Scan(&d); err != nil {
			return nil, fmt.Errorf("scan activity day: %w", err)
		}
		y, m, dd := d.Date()
		out = append(out, time.Date(y, m, dd, 0, 0, 0, 0, time.UTC))
	}
	return out, rows.Err()
}

// currentFrom — длина серии, заканчивающейся сегодня или вчера; desc — дни по убыванию, ≤ today.
func currentFrom(desc []time.Time, today time.Time) int {
	if len(desc) == 0 {
		return 0
	}
	expect := today
	if !desc[0].Equal(today) {
		expect = today.AddDate(0, 0, -1)
	}
	n := 0
	for _, d := range desc {
		if !d.Equal(expect) {
			break
		}
		n++
		expect = expect.AddDate(0, 0, -1)
	}
	return n
}

// Current — текущая серия пользователя на момент at (по его текущему поясу).
func Current(ctx context.Context, q Querier, userID uuid.UUID, at time.Time) (int, error) {
	loc, _, err := userLocation(ctx, q, userID)
	if err != nil {
		return 0, fmt.Errorf("select time zone: %w", err)
	}
	today := civilDate(at, loc)
	desc, err := days(ctx, q, userID, today, currentWindowDays)
	if err != nil {
		return 0, err
	}
	return currentFrom(desc, today), nil
}

// Tracker записывает день активности в транзакции попытки (learning.StreakTracker).
type Tracker struct{}

var _ learning.StreakTracker = Tracker{}

// OnAttempt: для новой успешной попытки вставляет день (ON CONFLICT DO NOTHING — засчитывает
// первая попытка дня); extended_today — эта ли попытка создала строку дня. Для повтора по
// ключу at — время исходной попытки, поэтому ответ совпадает с исходным.
func (Tracker) OnAttempt(ctx context.Context, tx *sql.Tx, userID, attemptID uuid.UUID, at time.Time, passed, created bool) (learning.AttemptStreak, error) {
	var out learning.AttemptStreak
	if created && passed {
		loc, _, err := userLocation(ctx, tx, userID)
		if err != nil {
			return out, fmt.Errorf("select time zone: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO learning_activity_days (user_id, activity_date, first_attempt_id)
			 VALUES ($1, $2::date, $3)
			 ON CONFLICT (user_id, activity_date) DO NOTHING`,
			userID, civilDate(at, loc).Format(dateLayout), attemptID); err != nil {
			return out, fmt.Errorf("insert activity day: %w", err)
		}
	}
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM learning_activity_days WHERE first_attempt_id = $1)`, attemptID).
		Scan(&out.ExtendedToday); err != nil {
		return out, fmt.Errorf("select attempt day: %w", err)
	}
	n, err := Current(ctx, tx, userID, at)
	if err != nil {
		return out, err
	}
	out.CurrentStreak = n
	return out, nil
}

// Day — день недели в ответе.
type Day struct {
	Date      string `json:"date"`
	Completed bool   `json:"completed"`
}

// Streak — GET /api/v1/learning/streak.
type Streak struct {
	CurrentStreak    int     `json:"current_streak"`
	LongestStreak    int     `json:"longest_streak"`
	TodayCompleted   bool    `json:"today_completed"`
	LastActivityDate *string `json:"last_activity_date"`
	TimeZone         string  `json:"time_zone"`
	Week             []Day   `json:"week"`
}

// Service читает серию пользователя.
type Service struct {
	db  *sql.DB
	now func() time.Time
}

// NewService создаёт сервис; now — часы (в проде time.Now, в тестах — фиксированные).
func NewService(db *sql.DB, now func() time.Time) *Service { return &Service{db: db, now: now} }

// ErrUserGone — пользователь токена не найден.
var ErrUserGone = errors.New("user not found")

// Get — серия пользователя на текущий момент.
func (s *Service) Get(ctx context.Context, userID uuid.UUID) (Streak, error) {
	loc, tz, err := userLocation(ctx, s.db, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return Streak{}, ErrUserGone
	}
	if err != nil {
		return Streak{}, fmt.Errorf("select time zone: %w", err)
	}
	today := civilDate(s.now(), loc)
	desc, err := days(ctx, s.db, userID, today, currentWindowDays)
	if err != nil {
		return Streak{}, err
	}
	out := Streak{TimeZone: tz, CurrentStreak: currentFrom(desc, today), Week: make([]Day, 0, 7)}
	done := make(map[time.Time]bool, len(desc))
	for _, d := range desc {
		done[d] = true
	}
	out.TodayCompleted = done[today]
	for i := 6; i >= 0; i-- {
		d := today.AddDate(0, 0, -i)
		out.Week = append(out.Week, Day{Date: d.Format(dateLayout), Completed: done[d]})
	}
	var last sql.NullTime
	if err := s.db.QueryRowContext(ctx,
		`SELECT max(activity_date) FROM learning_activity_days WHERE user_id = $1`, userID).Scan(&last); err != nil {
		return Streak{}, fmt.Errorf("select last day: %w", err)
	}
	if last.Valid {
		v := last.Time.Format(dateLayout)
		out.LastActivityDate = &v
	}
	// Лучшая серия — «острова» подряд идущих дат: date − row_number постоянна внутри острова.
	if err := s.db.QueryRowContext(ctx,
		`SELECT coalesce(max(n), 0) FROM (
		   SELECT count(*) AS n FROM (
		     SELECT activity_date - (row_number() OVER (ORDER BY activity_date))::int AS grp
		     FROM learning_activity_days WHERE user_id = $1) s
		   GROUP BY grp) t`, userID).Scan(&out.LongestStreak); err != nil {
		return Streak{}, fmt.Errorf("select longest streak: %w", err)
	}
	return out, nil
}
