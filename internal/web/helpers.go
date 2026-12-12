package web

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/infrastructure/security"
)

// NonceFrom returns the per-request CSP nonce installed by middleware.
func NonceFrom(r *http.Request) string {
	value, _ := r.Context().Value(nonceKey).(string)
	return value
}

// CurrentUser resolves the authenticated administrator for a request.
func CurrentUser(r *http.Request) (*entities.User, error) {
	cookie, err := r.Cookie(security.SessionCookieName)
	if err != nil || cookie.Value == "" {
		return nil, domainerrors.ErrUnauthorized
	}
	return Services(r).Identity.UserFromSession(r.Context(), cookie.Value)
}

// RenderMarkdown returns sanitized HTML. GHP's <go=expr/> always escapes, so
// pages write this value with io.WriteString(w, ...) instead.
func RenderMarkdown(r *http.Request, source string) string {
	html, err := Services(r).Markdown.Render(source)
	if err != nil {
		return "<p>Conteúdo indisponível.</p>"
	}
	return html
}

// RedirectWithFlash sets a one-shot feedback cookie and redirects.
func RedirectWithFlash(w http.ResponseWriter, r *http.Request, location, message string) {
	secure := Services(r).Config.CookieSecure
	security.SetFlashCookie(w, message, secure)
	http.Redirect(w, r, location, http.StatusSeeOther)
}

// Active returns the navigation marker for the current section.
func Active(r *http.Request, section string) string {
	path := r.URL.Path
	switch section {
	case "home":
		if path == "/" {
			return "active"
		}
	case "posts":
		if path == "/posts" || strings.HasPrefix(path, "/posts/") {
			return "active"
		}
	case "tags":
		if strings.HasPrefix(path, "/tags/") {
			return "active"
		}
	case "about":
		if path == "/about" {
			return "active"
		}
	case "admin":
		if strings.HasPrefix(path, "/admin") {
			return "active"
		}
	}
	return ""
}

// ParsePage reads a one-based page number from the query string.
func ParsePage(r *http.Request) int {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		return 1
	}
	return page
}

// TagsForPost resolves the display tags assigned to a post.
func TagsForPost(r *http.Request, post *entities.Post) []entities.Tag {
	tags, err := Services(r).Tags.FindByIDs(r.Context(), post.Tags())
	if err != nil {
		return nil
	}
	return tags
}

// SafeRedirectPath accepts only local absolute paths, preventing open
// redirects through the login `next` parameter.
func SafeRedirectPath(raw string) string {
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.Contains(raw, "\\") {
		return "/admin"
	}
	return raw
}

// ParseID reads a UUID route parameter from the request path.
func ParseID(r *http.Request, name string) (string, error) {
	value := r.PathValue(name)
	if value == "" {
		return "", domainerrors.ErrNotFound
	}
	return value, nil
}

// NewNonce generates a CSP nonce for one response.
func NewNonce() (string, error) {
	var raw [18]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return base64.RawStdEncoding.EncodeToString(raw[:]), nil
}

// IsUnauthorized reports whether err means the visitor is not authenticated.
func IsUnauthorized(err error) bool { return errors.Is(err, domainerrors.ErrUnauthorized) }

// RequireAdmin redirects anonymous visitors to login and reports whether the
// page may continue. Pages call it in their leading <go> block.
func RequireAdmin(w http.ResponseWriter, r *http.Request) bool {
	if _, err := CurrentUser(r); err != nil {
		target := "/login?next=" + url.QueryEscape(r.URL.Path)
		http.Redirect(w, r, target, http.StatusSeeOther)
		return false
	}
	return true
}

// SignIn stores the session cookie after successful authentication.
func SignIn(w http.ResponseWriter, r *http.Request, sessionID string) {
	security.SetSessionCookie(w, sessionID, Services(r).Config.CookieSecure, Services(r).Config.SessionTTL)
}

// SignOut clears the session cookie on logout.
func SignOut(w http.ResponseWriter, r *http.Request) {
	security.ClearSessionCookie(w, Services(r).Config.CookieSecure)
}
