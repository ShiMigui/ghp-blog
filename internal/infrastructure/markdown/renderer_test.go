package markdown_test

import (
	"strings"
	"testing"

	"github.com/ShiMigui/ghp-blog/internal/infrastructure/markdown"
)

func TestRenderSupportsEditorialMarkdown(t *testing.T) {
	source := `# Título

Texto com **negrito**, [link](https://example.com) e ` + "`código`" + `.

| a | b |
| - | - |
| 1 | 2 |

- [x] tarefa
- [ ] outra

> citação

` + "```go\nfmt.Println(\"olá\")\n```"
	html, err := markdown.NewRenderer().Render(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"<h1", "<table", "<blockquote", "<code", "<input", "<strong"} {
		if !strings.Contains(html, fragment) {
			t.Fatalf("missing %q in %s", fragment, html)
		}
	}
}

func TestRenderSanitizesDangerousMarkup(t *testing.T) {
	renderer := markdown.NewRenderer()
	cases := []struct {
		name    string
		source  string
		forbid  []string
		require []string
	}{
		{
			name:   "script tag",
			source: "<script>alert('x')</script>\n\nTexto",
			forbid: []string{"<script", "alert("},
		},
		{
			name:   "event handler",
			source: `<img src="x" onerror="alert(1)">`,
			forbid: []string{"onerror", "alert(1)"},
		},
		{
			name:   "javascript url",
			source: "[clique](javascript:alert(1))",
			forbid: []string{"javascript:"},
		},
		{
			name:   "iframe embed",
			source: `<iframe src="https://evil.example"></iframe>`,
			forbid: []string{"<iframe"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			html, err := renderer.Render(tc.source)
			if err != nil {
				t.Fatal(err)
			}
			for _, fragment := range tc.forbid {
				if strings.Contains(strings.ToLower(html), strings.ToLower(fragment)) {
					t.Fatalf("forbidden %q in %s", fragment, html)
				}
			}
		})
	}
}

func TestRenderIsReproducible(t *testing.T) {
	renderer := markdown.NewRenderer()
	first, err := renderer.Render("# Um\n\nTexto")
	if err != nil {
		t.Fatal(err)
	}
	second, err := renderer.Render("# Um\n\nTexto")
	if err != nil || first != second {
		t.Fatalf("rendering is not reproducible: %q vs %q (%v)", first, second, err)
	}
}
