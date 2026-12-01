package goal

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/MuhammedJavad/atm/pkg/ddd"
	"github.com/MuhammedJavad/atm/pkg/markdown"
	"github.com/MuhammedJavad/atm/pkg/snowflake"
)

type Goal struct {
	ddd.Aggregate
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	Description *string
	Title       string
	Type        Type
	ParentID    *uint64
	In          time.Time
}

func New(
	userID, title, kind string,
	parent *Goal,
	in time.Time,
	description *string) (g Goal, e error) {
	if userID == "" {
		return g, ErrUserIDRequired
	}

	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 300 {
		return g, ErrInvalidTitle
	}
	g.Title = strings.TrimSpace(title)

	if g.Type, e = ParseType(kind); e != nil {
		return g, e
	}

	if e = g.setIn(in); e != nil {
		return g, e
	}

	g.Aggregate = ddd.NewAggregate(snowflake.Generate(), userID, "goal")
	if e = g.setParent(parent); e != nil {
		return g, e
	}

	if err := markdown.Parse(description); err != nil {
		return g, ErrInvalidDescription
	}
	g.Description = description

	g.CreatedAt = time.Now().UTC()
	return g, nil
}

func (g *Goal) Edit(
	title, kind string,
	parent *Goal,
	in time.Time,
	description *string) (e error) {
	candidate := *g

	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 300 {
		return ErrInvalidTitle
	}
	candidate.Title = strings.TrimSpace(title)

	if candidate.Type, e = ParseType(kind); e != nil {
		return e
	}

	if e = candidate.setIn(in); e != nil {
		return e
	}

	if e = candidate.setParent(parent); e != nil {
		return e
	}

	if err := markdown.Parse(description); err != nil {
		return ErrInvalidDescription
	}
	candidate.Description = description

	now := time.Now().UTC()
	candidate.UpdatedAt = &now
	*g = candidate

	return nil
}

func (g *Goal) Delete(userId string) error {
	if g.User() != userId {
		return ErrInvalidUserID
	}
	return nil
}

func (g *Goal) setParent(parent *Goal) error {
	g.ParentID = nil
	if parent == nil {
		return nil
	}

	if g.Type == Year {
		return nil
	}

	if parent.User() != g.User() || (g.Aggregate != nil && parent.ID() == g.ID()) ||
		parent.Type != Year ||
		parent.In.Year() != g.In.Year() {
		e := ErrInvalidParent
		return e
	}
	id := parent.ID()
	g.ParentID = &id
	return nil
}

func (g *Goal) setIn(in time.Time) error {
	if in.IsZero() {
		return ErrInRequired
	}

	month := in.Month()
	if g.Type == Year {
		month = time.January
	}

	g.In = time.Date(in.Year(), month, 1, 0, 0, 0, 0, time.UTC)
	return nil
}
