package security_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/ShiMigui/ghp-blog/internal/infrastructure/security"
)

func TestArgon2idVerify(t *testing.T) {
	ctx := context.Background()
	hash, err := (security.Hasher{}).Hash(ctx, "senha-forte")
	if err != nil {
		t.Fatal(err)
	}
	if !security.LooksEncoded(hash) {
		t.Fatalf("unexpected hash format: %q", hash)
	}
	ok, err := (security.Hasher{}).Verify(ctx, hash, "senha-forte")
	if err != nil || !ok {
		t.Fatalf("valid password rejected: %v %v", ok, err)
	}
	ok, err = (security.Hasher{}).Verify(ctx, hash, "senha-errada")
	if err != nil || ok {
		t.Fatalf("wrong password accepted: %v %v", ok, err)
	}
}

func TestCSRFTokenAndMiddleware(t *testing.T) {
	csrf := security.NewCSRF(strings.Repeat("s", 40), false)
	token, err := csrf.Generate()
	if err != nil || !csrf.Valid(token) {
		t.Fatalf("generated token invalid: %q %v", token, err)
	}
	if csrf.Valid(token+"x") || csrf.Valid("abc.def") {
		t.Fatal("tampered token accepted")
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handler := csrf.Middleware(next)

	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/", nil))
	cookie := get.Result().Cookies()
	if len(cookie) == 0 || !csrf.Valid(cookie[0].Value) {
		t.Fatalf("no CSRF cookie: %+v", cookie)
	}
	form := url.Values{security.CSRFFormField: {cookie[0].Value}}
	post := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post.AddCookie(cookie[0])
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, post)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("valid CSRF rejected: %d", rec.Code)
	}

	badPost := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	badPost.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, badPost)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("missing CSRF accepted: %d", rec.Code)
	}
}

func TestRateLimiter(t *testing.T) {
	limiter := security.NewLimiter(2, time.Minute)
	if !limiter.Allow("1.2.3.4") || !limiter.Allow("1.2.3.4") {
		t.Fatal("first two requests should be allowed")
	}
	if limiter.Allow("1.2.3.4") {
		t.Fatal("third request should be blocked")
	}
	if !limiter.Allow("5.6.7.8") {
		t.Fatal("different client should be allowed")
	}
}
