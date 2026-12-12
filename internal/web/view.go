package web

import (
	"context"
	"net/http"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
)

type viewKey int

const (
	pageViewKey viewKey = iota
	postKey
	postsKey
	commentKey
	commentsKey
	tagsKey
	pageInfoKey
)

// PageView carries the head metadata set by a page before requiring the head
// fragment. GHP also compiles partials as standalone pages, so partials must
// never depend on variables declared by the including page.
type PageView struct {
	Title       string
	Description string
}

func WithPageView(ctx context.Context, view PageView) context.Context {
	return context.WithValue(ctx, pageViewKey, view)
}

func PageViewFrom(r *http.Request) PageView {
	view, _ := r.Context().Value(pageViewKey).(PageView)
	return view
}

func WithPost(ctx context.Context, post *entities.Post) context.Context {
	return context.WithValue(ctx, postKey, post)
}

func PostFrom(r *http.Request) *entities.Post {
	post, _ := r.Context().Value(postKey).(*entities.Post)
	return post
}

func WithPosts(ctx context.Context, posts []entities.Post) context.Context {
	return context.WithValue(ctx, postsKey, posts)
}

func PostsFrom(r *http.Request) []entities.Post {
	posts, _ := r.Context().Value(postsKey).([]entities.Post)
	return posts
}

func WithComment(ctx context.Context, comment *entities.Comment) context.Context {
	return context.WithValue(ctx, commentKey, comment)
}

func CommentFrom(r *http.Request) *entities.Comment {
	comment, _ := r.Context().Value(commentKey).(*entities.Comment)
	return comment
}

func WithComments(ctx context.Context, comments []entities.Comment) context.Context {
	return context.WithValue(ctx, commentsKey, comments)
}

func CommentsFrom(r *http.Request) []entities.Comment {
	comments, _ := r.Context().Value(commentsKey).([]entities.Comment)
	return comments
}

func WithTags(ctx context.Context, tags []entities.Tag) context.Context {
	return context.WithValue(ctx, tagsKey, tags)
}

func TagsFrom(r *http.Request) []entities.Tag {
	tags, _ := r.Context().Value(tagsKey).([]entities.Tag)
	return tags
}

type PageInfo struct {
	Page     int
	HasNext  bool
	BasePath string
}

func WithPageInfo(ctx context.Context, info PageInfo) context.Context {
	return context.WithValue(ctx, pageInfoKey, info)
}

func PageInfoFrom(r *http.Request) PageInfo {
	info, _ := r.Context().Value(pageInfoKey).(PageInfo)
	return info
}
