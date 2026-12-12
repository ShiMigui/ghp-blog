// Package markdown defines the rendering boundary used by publication pages.
package markdown

// Renderer converts Markdown source into sanitized HTML. The implementation
// lives in infrastructure/markdown.
type Renderer interface {
	Render(source string) (string, error)
}

type Service struct {
	renderer Renderer
}

func NewService(renderer Renderer) *Service {
	return &Service{renderer: renderer}
}

// Render produces HTML that is safe to write directly to the response. The
// renderer must apply an allowlist sanitizer to the generated HTML.
func (s *Service) Render(source string) (string, error) {
	return s.renderer.Render(source)
}
