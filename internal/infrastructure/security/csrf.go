package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

const (
	CSRFCookieName    = "csrf_token"
	CSRFFormField     = "csrf_token"
	SessionCookieName = "session"
)

// CSRF implements signed double-submit cookie protection. The token is
// stateless: a random nonce plus an HMAC of that nonce with the server secret.
type CSRF struct {
	secret []byte
	secure bool
}

func NewCSRF(secret string, secure bool) *CSRF {
	return &CSRF{secret: []byte(secret), secure: secure}
}

func (c *CSRF) signature(nonce string) string {
	mac := hmac.New(sha256.New, c.secret)
	mac.Write([]byte(nonce))
	return hex.EncodeToString(mac.Sum(nil))
}

// Generate returns a fresh token.
func (c *CSRF) Generate() (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	nonce := base64.RawURLEncoding.EncodeToString(raw[:])
	return nonce + "." + c.signature(nonce), nil
}

// Valid checks the token signature in constant time.
func (c *CSRF) Valid(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || parts[0] == "" {
		return false
	}
	return hmac.Equal([]byte(parts[1]), []byte(c.signature(parts[0])))
}

// SetCookie writes the signed token cookie with the configured attributes.
func (c *CSRF) SetCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     CSRFCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   c.secure,
		MaxAge:   int((12 * time.Hour) / time.Second),
	})
}

// Middleware ensures a token cookie exists and verifies state-changing
// requests. Pages read the token from the request context via internal/web.
func (c *CSRF) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(CSRFCookieName)
		token := ""
		if err == nil && c.Valid(cookie.Value) {
			token = cookie.Value
		} else {
			token, err = c.Generate()
			if err != nil {
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			c.SetCookie(w, token)
		}
		if isStateChanging(r.Method) {
			submitted := r.FormValue(CSRFFormField)
			if submitted == "" {
				submitted = r.Header.Get("X-CSRF-Token")
			}
			if submitted != token || !c.Valid(submitted) {
				http.Error(w, "invalid CSRF token", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// TokenFromRequest returns the verified token installed by Middleware.
func (c *CSRF) TokenFromRequest(r *http.Request) string {
	if cookie, err := r.Cookie(CSRFCookieName); err == nil && c.Valid(cookie.Value) {
		return cookie.Value
	}
	return ""
}

func isStateChanging(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}
