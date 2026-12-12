package seed

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/ShiMigui/ghp-blog/internal/application"
	"github.com/ShiMigui/ghp-blog/internal/application/publishing"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

// Run creates the seed articles only when the blog has no posts at all.
func Run(ctx context.Context, container *application.Container, logger *slog.Logger) error {
	page, err := valueobjects.NewPagination(1, 1)
	if err != nil {
		return err
	}
	existing, err := container.Posts.ListAll(ctx, page)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	username, err := valueobjects.NewUsername(container.Config.RootName)
	if err != nil {
		return err
	}
	author, err := container.Users.FindByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, domainerrors.ErrNotFound) {
			return fmt.Errorf("seed: root user not initialized")
		}
		return err
	}
	for _, article := range Articles {
		_, err := container.Publishing.CreatePost(ctx, author.ID(), publishing.PostInput{
			Title:     article.Title,
			Slug:      article.Slug,
			Excerpt:   article.Excerpt,
			Content:   article.Content,
			TagNames:  article.Tags,
			Published: article.Published,
		})
		if err != nil {
			return fmt.Errorf("seed %q: %w", article.Slug, err)
		}
	}
	logger.Info("seeded editorial articles", "count", len(Articles))
	return nil
}
