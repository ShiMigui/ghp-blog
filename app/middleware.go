package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/ShiMigui/ghp-blog/internal/application"
	"github.com/ShiMigui/ghp-blog/internal/infrastructure/security"
	"github.com/ShiMigui/ghp-blog/internal/web"
)

type middlewareConfig struct {
	container *application.Container
	csrf      *security.CSRF
	limiter   *security.Limiter
}

// withMiddleware is the single HTTP adapter around the generated GHP mux.
// Page handlers themselves decide authentication and business behavior.
func withMiddleware(next http.Handler, cfg middlewareConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce, err := web.NewNonce()
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		setSecurityHeaders(w, nonce, cfg.container.Config.IsProduction())

		// GHP discovers every .ghp file, including partials. Those must not be
		// reachable as public pages.
		if strings.HasPrefix(r.URL.Path, "/partials/") || strings.HasPrefix(r.URL.Path, "/components/") {
			http.NotFound(w, r)
			return
		}

		if limitedRoute(r) && !cfg.limiter.Allow(security.ClientKey(r)) {
			w.Header().Set("Retry-After", "60")
			http.Error(w, "muitas tentativas", http.StatusTooManyRequests)
			return
		}

		token, err := csrfToken(w, r, cfg.csrf)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if isStateChanging(r.Method) {
			submitted := r.FormValue(security.CSRFFormField)
			if submitted == "" {
				submitted = r.Header.Get("X-CSRF-Token")
			}
			if submitted != token || !cfg.csrf.Valid(submitted) {
				http.Error(w, "token CSRF inválido", http.StatusForbidden)
				return
			}
		}

		flash := security.ReadFlash(r, w, cfg.container.Config.CookieSecure)
		ctx := web.WithValues(r.Context(), web.RequestValues{
			Container: cfg.container,
			CSRFToken: token,
			Flash:     flash,
			Nonce:     nonce,
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func csrfToken(w http.ResponseWriter, r *http.Request, csrf *security.CSRF) (string, error) {
	if cookie, err := r.Cookie(security.CSRFCookieName); err == nil && csrf.Valid(cookie.Value) {
		return cookie.Value, nil
	}
	token, err := csrf.Generate()
	if err != nil {
		return "", err
	}
	csrf.SetCookie(w, token)
	return token, nil
}

func limitedRoute(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	// Markdown preview is a read-only render used on every editor keystroke;
	// it must not consume the login/admin submission budget.
	if r.URL.Path == "/admin/preview" {
		return false
	}
	return r.URL.Path == "/login" || strings.HasPrefix(r.URL.Path, "/posts/") || strings.HasPrefix(r.URL.Path, "/admin/")
}

func isStateChanging(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func setSecurityHeaders(w http.ResponseWriter, nonce string, production bool) {
	header := w.Header()
	header.Set("Content-Security-Policy", fmt.Sprintf(
		"default-src 'self'; script-src 'self' 'nonce-%s'; style-src 'self' 'unsafe-inline'; "+
			"img-src 'self' data:; font-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'",
		nonce))
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-Frame-Options", "DENY")
	header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	if production {
		header.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}
}
