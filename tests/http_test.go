package tests_test

import (
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestGHPApplication exercises the real built binary with real PostgreSQL.
// It is gated by INTEGRATION_DB because it needs a running database and the
// GHP CLI (set GHP_BIN when the installed binary is outdated).
func TestGHPApplication(t *testing.T) {
	if os.Getenv("INTEGRATION_DB") == "" {
		t.Skip("set INTEGRATION_DB=1 to run HTTP integration tests")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	ghpBin := os.Getenv("GHP_BIN")
	if ghpBin == "" {
		ghpBin, err = exec.LookPath("ghp")
		if err != nil {
			t.Fatal("GHP CLI not found; set GHP_BIN")
		}
	}
	binary := filepath.Join(t.TempDir(), "blog-app")
	build := exec.Command(ghpBin, "build", "-p", root, "-e", "app", "-o", binary)
	build.Dir = root
	build.Stdin = strings.NewReader("\n")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("ghp build failed: %v\n%s", err, output)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	server := exec.Command(binary)
	server.Dir = root
	server.Env = append(os.Environ(),
		"APP_PORT="+itoa(port),
		"DB_HOST="+envOr("TEST_DB_HOST", "127.0.0.1"),
		"DB_PORT="+envOr("TEST_DB_PORT", "55433"),
		"DB_NAME="+envOr("TEST_DB_NAME", "blog_test"),
		"DB_USER="+envOr("TEST_DB_USER", "blog"),
		"DB_PASS="+envOr("TEST_DB_PASS", "blog"),
		"DB_SSLMODE=disable",
		"ROOT_NAME=root",
		"ROOT_PASS=senha-forte",
		"SESSION_SECRET="+strings.Repeat("s", 40),
		"STORAGE_PATH="+filepath.Join(t.TempDir(), "uploads"),
		"RATE_LIMIT=100",
		"PUBLIC_PATH=app/public",
		"MIGRATIONS_PATH=internal/infrastructure/persistence/postgres/migrations",
	)
	server.Stdout = os.Stderr
	server.Stderr = os.Stderr
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = server.Process.Kill()
		_, _ = server.Process.Wait()
	}()

	base := "http://127.0.0.1:" + itoa(port)
	waitReady(t, base)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{
		Jar: jar,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: 5 * time.Second,
	}

	for _, path := range []string{"/", "/posts", "/about", "/login"} {
		response := get(t, client, base+path)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: %d", path, response.StatusCode)
		}
		body, _ := io.ReadAll(response.Body)
		response.Body.Close()
		if !strings.Contains(string(body), "<html") {
			t.Fatalf("GET %s did not render an HTML page", path)
		}
	}

	if response := get(t, client, base+"/partials/head"); response.StatusCode != http.StatusNotFound {
		t.Fatalf("partial route should be blocked: %d", response.StatusCode)
	}
	if response := get(t, client, base+"/posts/draft-does-not-exist"); response.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown post should be 404: %d", response.StatusCode)
	}
	if response := get(t, client, base+"/admin"); response.StatusCode != http.StatusSeeOther {
		t.Fatalf("anonymous admin should redirect: %d", response.StatusCode)
	}

	response := get(t, client, base+"/login")
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if !strings.Contains(string(body), `name="csrf_token"`) {
		t.Fatal("login form has no CSRF field")
	}
	token := csrfFromJar(jar, base)

	form := url.Values{
		"csrf_token": {token},
		"username":   {"root"},
		"password":   {"senha-forte"},
		"next":       {"/admin"},
	}
	response = post(t, client, base+"/login", form)
	if response.StatusCode != http.StatusSeeOther {
		t.Fatalf("login POST: %d", response.StatusCode)
	}
	response.Body.Close()
	if response := get(t, client, base+"/admin"); response.StatusCode != http.StatusOK {
		t.Fatalf("authenticated admin: %d", response.StatusCode)
	}

	// Markdown preview: authenticated, CSRF-protected, sanitized HTML fragment.
	previewRequest, err := http.NewRequest(
		http.MethodPost, base+"/admin/preview",
		strings.NewReader(url.Values{"content": {"# Prévia\n\n<script>alert(1)</script>"}}.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	previewRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	previewRequest.Header.Set("X-CSRF-Token", token)
	previewResponse, err := client.Do(previewRequest)
	if err != nil {
		t.Fatal(err)
	}
	previewBody, _ := io.ReadAll(previewResponse.Body)
	previewResponse.Body.Close()
	if previewResponse.StatusCode != http.StatusOK {
		t.Fatalf("preview POST: %d", previewResponse.StatusCode)
	}
	if !strings.Contains(string(previewBody), "<h1") {
		t.Fatalf("preview did not render Markdown: %s", previewBody)
	}
	if strings.Contains(string(previewBody), "<script>") {
		t.Fatalf("preview returned unsanitized HTML: %s", previewBody)
	}

	bad := url.Values{"csrf_token": {"invalid"}, "username": {"root"}, "password": {"senha-forte"}}
	if response := post(t, client, base+"/login", bad); response.StatusCode != http.StatusForbidden {
		t.Fatalf("invalid CSRF should be 403: %d", response.StatusCode)
	}

	// Create an article through the GHP editor so the test does not depend
	// on seed data or on the order of other integration tests.
	newPost := url.Values{
		"csrf_token": {token},
		"title":      {"HTTP Integration"},
		"content":    {"# Teste\n\nTexto publicado."},
		"published":  {"on"},
	}
	response = post(t, client, base+"/admin/posts/new", newPost)
	if response.StatusCode != http.StatusSeeOther {
		t.Fatalf("create post: %d", response.StatusCode)
	}
	response.Body.Close()
	response = get(t, client, base+"/posts")
	listing, _ := io.ReadAll(response.Body)
	response.Body.Close()
	match := regexp.MustCompile(`href="/posts/([a-z0-9-]+)"`).FindSubmatch(listing)
	if len(match) != 2 {
		t.Fatalf("no published article found in listing: %s", listing)
	}
	articlePath := "/posts/" + string(match[1])
	response = get(t, client, base+articlePath)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: %d", articlePath, response.StatusCode)
	}
	response.Body.Close()

	commentForm := url.Values{
		"csrf_token":  {token},
		"author_name": {"Visitante"},
		"content":     {"Ótimo artigo"},
	}
	response = post(t, client, base+articlePath, commentForm)
	if response.StatusCode != http.StatusSeeOther {
		t.Fatalf("comment POST: %d", response.StatusCode)
	}
	response.Body.Close()

	xssForm := url.Values{
		"csrf_token":  {token},
		"author_name": {"Visitante"},
		"content":     {"<script>alert('xss')</script>"},
	}
	response = post(t, client, base+articlePath, xssForm)
	response.Body.Close()
	response = get(t, client, base+"/admin/comments")
	moderationPage, _ := io.ReadAll(response.Body)
	response.Body.Close()
	commentMatches := regexp.MustCompile(`name="comment_id" value="([a-f0-9-]+)"`).FindAllSubmatch(moderationPage, -1)
	if len(commentMatches) == 0 {
		t.Fatalf("no pending comments in moderation page: %s", moderationPage)
	}
	for _, commentMatch := range commentMatches {
		approve := url.Values{
			"csrf_token": {token},
			"comment_id": {string(commentMatch[1])},
			"action":     {"approve"},
		}
		response = post(t, client, base+"/admin/comments", approve)
		if response.StatusCode != http.StatusSeeOther {
			t.Fatalf("moderation POST: %d", response.StatusCode)
		}
		response.Body.Close()
	}
	response = get(t, client, base+articlePath)
	xssBody, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if strings.Contains(string(xssBody), "<script>alert('xss')</script>") {
		t.Fatal("comment rendered as trusted HTML")
	}
	if !strings.Contains(string(xssBody), "&lt;script&gt;") {
		t.Fatal("comment was not escaped")
	}

	logout := post(t, client, base+"/logout", url.Values{"csrf_token": {token}})
	if logout.StatusCode != http.StatusSeeOther {
		t.Fatalf("logout POST: %d", logout.StatusCode)
	}
	logout.Body.Close()
	if response := get(t, client, base+"/admin"); response.StatusCode != http.StatusSeeOther {
		t.Fatalf("session should be invalid after logout: %d", response.StatusCode)
	}
}

func waitReady(t *testing.T, base string) {
	t.Helper()
	for i := 0; i < 60; i++ {
		response, err := http.Get(base + "/")
		if err == nil {
			io.Copy(io.Discard, response.Body)
			response.Body.Close()
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("server did not become ready")
}

func get(t *testing.T, client *http.Client, target string) *http.Response {
	t.Helper()
	response, err := client.Get(target)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func post(t *testing.T, client *http.Client, target string, values url.Values) *http.Response {
	t.Helper()
	response, err := client.PostForm(target, values)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func csrfFromJar(jar http.CookieJar, base string) string {
	parsed, _ := url.Parse(base)
	for _, cookie := range jar.Cookies(parsed) {
		if cookie.Name == "csrf_token" {
			return cookie.Value
		}
	}
	return ""
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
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
