// Package markdown provides validated CommonMark descriptions.
package markdown

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"html"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

const MaxBytes = 65535

var ErrInvalid = errors.New(
	"description must be valid UTF-8 CommonMark, contain no raw HTML or unsafe URLs, and not exceed 65535 bytes",
)

// Text stores immutable Markdown. Its zero value is an empty description.
// CommonMark treats unmatched formatting delimiters as literal text.
type Text struct{ markdown string }

func New(markdown string) (*Text, error) {
	if len(markdown) > MaxBytes || !utf8.ValidString(markdown) {
		return nil, ErrInvalid
	}
	for _, r := range markdown {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return nil, ErrInvalid
		}
	}
	source := []byte(markdown)
	doc := goldmark.DefaultParser().Parse(text.NewReader(source))
	err := ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := n.(type) {
		case *ast.HTMLBlock, *ast.RawHTML:
			return ast.WalkStop, ErrInvalid
		case *ast.Link:
			if !safeURL(node.Destination) {
				return ast.WalkStop, ErrInvalid
			}
		case *ast.Image:
			if !safeURL(node.Destination) {
				return ast.WalkStop, ErrInvalid
			}
		case *ast.AutoLink:
			if !safeURL(node.URL(source)) {
				return ast.WalkStop, ErrInvalid
			}
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		return nil, err
	}
	return &Text{markdown: markdown}, nil
}

func safeURL(destination []byte) bool {
	s := html.UnescapeString(string(destination))
	// Normalize encoded destinations before applying the scheme allowlist.
	for i := 0; i < len(destination)+1; i++ {
		decoded, err := url.PathUnescape(s)
		if err != nil {
			return false
		}
		if decoded == s {
			break
		}
		s = decoded
	}
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	u, err := url.Parse(s)
	if err != nil || strings.HasPrefix(s, "//") || strings.Contains(s, "\\") {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "", "http", "https", "mailto":
		return true
	}
	return false
}

func (d *Text) String() string {
	if d == nil {
		return ""
	}
	return d.markdown
}
func (d *Text) MarshalJSON() ([]byte, error) {
	if d == nil {
		return []byte("null"), nil
	}
	return json.Marshal(d.markdown)
}
func (d *Text) Value() (driver.Value, error) {
	if d == nil {
		return nil, nil
	}
	return d.markdown, nil
}
func (d *Text) Scan(value any) error {
	var s string
	switch v := value.(type) {
	case nil:
		s = ""
	case string:
		s = v
	case []byte:
		s = string(v)
	default:
		return ErrInvalid
	}
	parsed, err := New(s)
	if err != nil {
		return err
	}
	*d = *parsed
	return nil
}

// Optional preserves the distinction between absent and empty descriptions.
func Optional(markdown *string) (*Text, error) {
	if markdown == nil {
		return nil, nil
	}
	return New(*markdown)
}

func Parse(markdown *string) error {
	if markdown == nil {
		return nil
	}
	_, err := New(*markdown)
	if err != nil {
		return err
	}

	return nil
}
