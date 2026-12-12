// Package web is the thin adapter between GHP-generated handlers and backend
// application services. GHP gives every page only (w, r); the composition root
// installs the container and per-request values into the request context.
package web

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ShiMigui/ghp-blog/internal/application"
	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
)

type contextKey int

const (
	containerKey contextKey = iota
	csrfKey
	flashKey
	nonceKey
)

// RequestValues is installed once by middleware for every request.
type RequestValues struct {
	Container *application.Container
	CSRFToken string
	Flash     string
	Nonce     string
}

func WithValues(ctx context.Context, values RequestValues) context.Context {
	ctx = context.WithValue(ctx, containerKey, values.Container)
	ctx = context.WithValue(ctx, csrfKey, values.CSRFToken)
	ctx = context.WithValue(ctx, flashKey, values.Flash)
	return context.WithValue(ctx, nonceKey, values.Nonce)
}

// Services returns the application container for the current request.
func Services(r *http.Request) *application.Container {
	c, ok := r.Context().Value(containerKey).(*application.Container)
	if !ok || c == nil {
		panic("web: application container missing from request context")
	}
	return c
}

func CSRFFrom(r *http.Request) string {
	value, _ := r.Context().Value(csrfKey).(string)
	return value
}

func FlashFrom(r *http.Request) string {
	value, _ := r.Context().Value(flashKey).(string)
	return value
}

// Base is embedded into page view models so partials can rely on a stable
// shape for titles, active navigation, authentication and feedback.
type Base struct {
	Title       string
	Description string
	Active      string
	User        *entities.User
	CSRFToken   string
	Flash       string
}

// NewBase builds common page data. Authentication failures are treated as an
// anonymous visit; they never abort a public page.
func NewBase(r *http.Request, title string) Base {
	base := Base{
		Title:     title,
		CSRFToken: CSRFFrom(r),
		Flash:     FlashFrom(r),
	}
	c, ok := r.Context().Value(containerKey).(*application.Container)
	if !ok || c == nil || c.Identity == nil {
		return base
	}
	cookie, err := r.Cookie("session")
	if err != nil || cookie.Value == "" {
		return base
	}
	user, err := c.Identity.UserFromSession(r.Context(), cookie.Value)
	if err == nil && user != nil {
		base.User = user
	} else if !errors.Is(err, domainerrors.ErrUnauthorized) {
		// Unexpected backend failures must not leak into a public page.
		base.User = nil
	}
	return base
}

// FormatDate renders a timestamp in Brazilian Portuguese.
func FormatDate(t time.Time) string {
	months := []string{
		"janeiro", "fevereiro", "março", "abril", "maio", "junho",
		"julho", "agosto", "setembro", "outubro", "novembro", "dezembro",
	}
	return itoa(t.Day()) + " de " + months[int(t.Month())-1] + " de " + itoa(t.Year())
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// ReadingTime estimates minutes of reading from the word count of Markdown.
func ReadingTime(markdown string) int {
	words := 0
	for _, field := range strings.Fields(markdown) {
		if utf8.RuneCountInString(field) > 1 {
			words++
		}
	}
	minutes := words / 200
	if minutes < 1 {
		return 1
	}
	return minutes
}

// Paginate returns the visible page and whether more results follow. The
// repository contract fetches pageSize+1 records for this purpose.
func Paginate[T any](items []T, pageSize int) ([]T, bool) {
	if pageSize < 1 {
		pageSize = 10
	}
	hasNext := len(items) > pageSize
	if hasNext {
		items = items[:pageSize]
	}
	return items, hasNext
}

// Excerpt truncates plain text without cutting runes in half.
func Excerpt(text string, max int) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) <= max {
		return string(runes)
	}
	return strings.TrimSpace(string(runes[:max])) + "…"
}
