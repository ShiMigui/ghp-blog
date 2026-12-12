package valueobjects

import (
	"strings"
	"unicode"
	"unicode/utf8"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
)

func invalid(field, message string) error {
	return domainerrors.NewValidationError(field, message)
}

func isASCIILower(r rune) bool { return r >= 'a' && r <= 'z' }

func isASCIIDigit(r rune) bool { return r >= '0' && r <= '9' }

func trimmedLength(s string) int {
	return utf8.RuneCountInString(strings.TrimSpace(s))
}

// Username is a case-normalized administrator login.
type Username struct {
	value string
}

func NewUsername(raw string) (Username, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if len(value) < 3 || len(value) > 32 {
		return Username{}, invalid("username", "must be between 3 and 32 characters")
	}
	for _, r := range value {
		if !isASCIILower(r) && !isASCIIDigit(r) && r != '_' {
			return Username{}, invalid("username", "may contain only letters, digits and underscores")
		}
	}
	if !strings.ContainsAny(value, "abcdefghijklmnopqrstuvwxyz") {
		return Username{}, invalid("username", "must contain at least one letter")
	}
	return Username{value: value}, nil
}

// MustUsername is intended for seeds and tests only.
func MustUsername(raw string) Username {
	v, err := NewUsername(raw)
	if err != nil {
		panic(err)
	}
	return v
}

func (u Username) String() string { return u.value }

func (u Username) Equal(other Username) bool { return u.value == other.value }

// PostTitle is the editorial title of a post.
type PostTitle struct {
	value string
}

func NewPostTitle(raw string) (PostTitle, error) {
	value := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(value)
	if n == 0 {
		return PostTitle{}, invalid("title", "is required")
	}
	if n > 200 {
		return PostTitle{}, invalid("title", "must be at most 200 characters")
	}
	return PostTitle{value: value}, nil
}

func (t PostTitle) String() string { return t.value }

// Slug is a URL-safe identifier shared by posts and tags.
type Slug struct {
	value string
}

func NewSlug(field, raw string) (Slug, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if len(value) == 0 || len(value) > 200 {
		return Slug{}, invalid(field, "must be between 1 and 200 characters")
	}
	parts := strings.Split(value, "-")
	for _, part := range parts {
		if part == "" {
			return Slug{}, invalid(field, "must not contain empty segments")
		}
		for _, r := range part {
			if !isASCIILower(r) && !isASCIIDigit(r) {
				return Slug{}, invalid(field, "may contain only lowercase letters, digits and hyphens")
			}
		}
	}
	return Slug{value: value}, nil
}

func NewPostSlug(raw string) (PostSlug, error) {
	s, err := NewSlug("slug", raw)
	return PostSlug{s}, err
}

// PostSlug is the unique URL segment of a post.
type PostSlug struct{ Slug }

func (s PostSlug) String() string { return s.Slug.value }

func (s PostSlug) Equal(other PostSlug) bool { return s.Slug.value == other.Slug.value }

func NewTagSlug(raw string) (TagSlug, error) {
	s, err := NewSlug("slug", raw)
	return TagSlug{s}, err
}

// TagSlug is the unique URL segment of a tag.
type TagSlug struct{ Slug }

func (s TagSlug) String() string { return s.Slug.value }

func (s TagSlug) Equal(other TagSlug) bool { return s.Slug.value == other.Slug.value }

// Excerpt is a short editorial summary. It may be empty.
type Excerpt struct {
	value string
}

func NewExcerpt(raw string) (Excerpt, error) {
	value := strings.TrimSpace(raw)
	if utf8.RuneCountInString(value) > 300 {
		return Excerpt{}, invalid("excerpt", "must be at most 300 characters")
	}
	return Excerpt{value: value}, nil
}

func (e Excerpt) String() string { return e.value }

// MarkdownContent is canonical post source. Rendering and sanitization happen
// in infrastructure, never here.
type MarkdownContent struct {
	value string
}

func NewMarkdownContent(raw string) (MarkdownContent, error) {
	value := strings.TrimSpace(raw)
	if utf8.RuneCountInString(value) > 200000 {
		return MarkdownContent{}, invalid("content", "is too long")
	}
	if !utf8.ValidString(value) {
		return MarkdownContent{}, invalid("content", "must be valid UTF-8")
	}
	return MarkdownContent{value: value}, nil
}

func (c MarkdownContent) String() string { return c.value }

// TagName is the human-readable label of a tag.
type TagName struct {
	value string
}

func NewTagName(raw string) (TagName, error) {
	value := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(value)
	if n == 0 {
		return TagName{}, invalid("name", "is required")
	}
	if n > 50 {
		return TagName{}, invalid("name", "must be at most 50 characters")
	}
	return TagName{value: value}, nil
}

func (n TagName) String() string { return n.value }

// CommentAuthorName is the display name of a comment author.
type CommentAuthorName struct {
	value string
}

func NewCommentAuthorName(raw string) (CommentAuthorName, error) {
	value := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(value)
	if n < 2 {
		return CommentAuthorName{}, invalid("author_name", "must be at least 2 characters")
	}
	if n > 80 {
		return CommentAuthorName{}, invalid("author_name", "must be at most 80 characters")
	}
	return CommentAuthorName{value: value}, nil
}

func (n CommentAuthorName) String() string { return n.value }

// CommentBody is plain text. It is never interpreted as Markdown or HTML.
type CommentBody struct {
	value string
}

func NewCommentBody(raw string) (CommentBody, error) {
	value := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(value)
	if n == 0 {
		return CommentBody{}, invalid("content", "is required")
	}
	if n > 5000 {
		return CommentBody{}, invalid("content", "must be at most 5000 characters")
	}
	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\t' && r != '\r' {
			return CommentBody{}, invalid("content", "contains invalid control characters")
		}
	}
	return CommentBody{value: value}, nil
}

func (b CommentBody) String() string { return b.value }
