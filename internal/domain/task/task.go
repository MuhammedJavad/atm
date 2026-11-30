package task

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/MuhammedJavad/atm/pkg/ddd"
	"github.com/MuhammedJavad/atm/pkg/markdown"
	"github.com/MuhammedJavad/atm/pkg/snowflake"
)

type Task struct {
	ddd.Aggregate
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	Description *string
	Title       string
	Notes       *string
	GoalID      *uint64
	Completed   bool
	WeekStart   time.Time
	On          time.Time
	Start       *string
	End         *string
}

func New(
	userID, title string,
	notes *string,
	goalID *uint64,
	weekStart, on time.Time,
	start, end *string,
	description *string) (t Task, e error) {
	if userID == "" {
		return t, ErrUserIDRequired
	}
	t.Aggregate = ddd.NewAggregate(snowflake.Generate(), userID, "task")
	if e = t.setTitle(title); e != nil {
		return t, e
	}
	if e = t.setNotes(notes); e != nil {
		return t, e
	}
	if e = t.setGoal(goalID); e != nil {
		return t, e
	}
	if e = t.setOn(weekStart, on); e != nil {
		return t, e
	}
	if e = t.setTimeRange(start, end); e != nil {
		return t, e
	}
	if err := markdown.Parse(description); err != nil {
		return t, err
	}
	t.Description = description

	t.CreatedAt = time.Now().UTC()
	return t, nil
}

func (t *Task) setTitle(title string) error {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 300 {
		return ErrInvalidTitle
	}
	t.Title = title
	return nil
}

func (t *Task) setNotes(notes *string) error {
	if notes != nil && utf8.RuneCountInString(*notes) > 1000 {
		return ErrInvalidNotes
	}
	t.Notes = notes
	return nil
}

func (t *Task) setGoal(goalID *uint64) error {
	if goalID != nil && *goalID == 0 {
		return ErrInvalidGoalID
	}
	t.GoalID = goalID
	return nil
}

func (t *Task) setOn(weekStart, on time.Time) error {
	if on.IsZero() {
		return ErrOnRequired
	}
	on = time.Date(on.Year(), on.Month(), on.Day(), 0, 0, 0, 0, time.UTC)
	days := (int(on.Weekday()) + 6) % 7
	monday := on.AddDate(0, 0, -days)
	if !weekStart.IsZero() && !weekStart.Equal(monday) {
		return ErrInvalidWeekStart
	}
	t.On, t.WeekStart = on, monday
	return nil
}

func (t *Task) setTimeRange(start, end *string) error {
	if (start == nil) != (end == nil) {
		return ErrIncompleteTimeRange
	}
	if start == nil {
		t.Start, t.End = nil, nil
		return nil
	}
	a, e := clock(*start)
	if e != nil {
		return e
	}
	b, e := clock(*end)
	if e != nil {
		return e
	}
	if !b.After(a) {
		return ErrInvalidTimeRange
	}
	x, y := a.Format(time.TimeOnly), b.Format(time.TimeOnly)
	t.Start, t.End = &x, &y
	return nil
}

func clock(s string) (time.Time, error) {
	for _, layout := range []string{"15:04", time.TimeOnly} {
		if t, e := time.Parse(layout, s); e == nil {
			return t, nil
		}
	}
	return time.Time{}, ErrInvalidTime
}
func (t *Task) Edit(
	title string,
	notes *string,
	goalID *uint64,
	weekStart, on time.Time,
	start, end *string, description *string) (e error) {
	candidate := *t
	if e = candidate.setTitle(title); e != nil {
		return e
	}
	if e = candidate.setNotes(notes); e != nil {
		return e
	}
	if e = candidate.setGoal(goalID); e != nil {
		return e
	}
	if e = candidate.setOn(weekStart, on); e != nil {
		return e
	}
	if e = candidate.setTimeRange(start, end); e != nil {
		return e
	}
	if err := markdown.Parse(description); err != nil {
		return err
	}
	candidate.Description = description

	now := time.Now().UTC()
	candidate.UpdatedAt = &now
	*t = candidate
	return nil
}
