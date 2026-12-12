// Package application wires backend use cases together. GHP pages receive an
// instance through the thin web adapter; they never construct services.
package application

import (
	"github.com/ShiMigui/ghp-blog/internal/application/comments"
	"github.com/ShiMigui/ghp-blog/internal/application/identity"
	"github.com/ShiMigui/ghp-blog/internal/application/markdown"
	"github.com/ShiMigui/ghp-blog/internal/application/media"
	"github.com/ShiMigui/ghp-blog/internal/application/publishing"
	"github.com/ShiMigui/ghp-blog/internal/config"
	"github.com/ShiMigui/ghp-blog/internal/domain/repositories"
)

// Container holds the application services used by the web layer.
type Container struct {
	Config     config.Config
	Users      repositories.UserRepository
	Posts      repositories.PostRepository
	Tags       repositories.TagRepository
	Comments   repositories.CommentRepository
	Sessions   repositories.SessionRepository
	Hasher     identity.PasswordHasher
	Identity   *identity.Service
	Publishing *publishing.Service
	Comment    *comments.Service
	Media      *media.Service
	Markdown   *markdown.Service
}
