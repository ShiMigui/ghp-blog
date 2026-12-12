// Package fakes provides in-memory repository implementations for
// application tests. They are deliberately simple and are not used in
// production.
package fakes

import (
	"context"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

type UserRepository struct {
	mu    sync.Mutex
	users map[string]*entities.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{users: make(map[string]*entities.User)}
}

func (r *UserRepository) Save(_ context.Context, user *entities.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[user.ID().String()] = user
	return nil
}

func (r *UserRepository) FindByID(_ context.Context, id valueobjects.UserID) (*entities.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if user, ok := r.users[id.String()]; ok {
		return user, nil
	}
	return nil, domainerrors.ErrNotFound
}

func (r *UserRepository) FindByUsername(_ context.Context, username valueobjects.Username) (*entities.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, user := range r.users {
		if user.Username().Equal(username) {
			return user, nil
		}
	}
	return nil, domainerrors.ErrNotFound
}

type SessionRepository struct {
	mu       sync.Mutex
	sessions map[string]*entities.Session
}

func NewSessionRepository() *SessionRepository {
	return &SessionRepository{sessions: make(map[string]*entities.Session)}
}

func (r *SessionRepository) Save(_ context.Context, session *entities.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[session.ID()] = session
	return nil
}

func (r *SessionRepository) FindByID(_ context.Context, id string) (*entities.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.sessions[id]; ok {
		return s, nil
	}
	return nil, domainerrors.ErrNotFound
}

func (r *SessionRepository) DeleteByID(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, id)
	return nil
}

func (r *SessionRepository) DeleteByUserID(_ context.Context, id valueobjects.UserID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key, s := range r.sessions {
		if s.UserID().Equal(id) {
			delete(r.sessions, key)
		}
	}
	return nil
}

func (r *SessionRepository) DeleteExpired(_ context.Context, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key, s := range r.sessions {
		if s.IsExpired(now) {
			delete(r.sessions, key)
		}
	}
	return nil
}

type TagRepository struct {
	mu   sync.Mutex
	tags map[string]*entities.Tag
}

func NewTagRepository() *TagRepository {
	return &TagRepository{tags: make(map[string]*entities.Tag)}
}

func (r *TagRepository) Save(_ context.Context, tag *entities.Tag) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tags[tag.ID().String()] = tag
	return nil
}

func (r *TagRepository) FindByID(_ context.Context, id valueobjects.TagID) (*entities.Tag, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if tag, ok := r.tags[id.String()]; ok {
		return tag, nil
	}
	return nil, domainerrors.ErrNotFound
}

func (r *TagRepository) FindBySlug(_ context.Context, slug valueobjects.TagSlug) (*entities.Tag, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, tag := range r.tags {
		if tag.Slug().Equal(slug) {
			return tag, nil
		}
	}
	return nil, domainerrors.ErrNotFound
}

func (r *TagRepository) FindByIDs(_ context.Context, ids []valueobjects.TagID) ([]entities.Tag, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]entities.Tag, 0, len(ids))
	for _, id := range ids {
		if tag, ok := r.tags[id.String()]; ok {
			out = append(out, *tag)
		}
	}
	return out, nil
}

func (r *TagRepository) ListAll(_ context.Context) ([]entities.Tag, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]entities.Tag, 0, len(r.tags))
	for _, tag := range r.tags {
		out = append(out, *tag)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name().String() < out[j].Name().String() })
	return out, nil
}

func (r *TagRepository) Delete(_ context.Context, id valueobjects.TagID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.tags, id.String())
	return nil
}

type PostRepository struct {
	mu    sync.Mutex
	posts map[string]*entities.Post
}

func NewPostRepository() *PostRepository {
	return &PostRepository{posts: make(map[string]*entities.Post)}
}

func (r *PostRepository) Save(_ context.Context, post *entities.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copy := *post
	r.posts[post.ID().String()] = &copy
	return nil
}

func (r *PostRepository) FindByID(_ context.Context, id valueobjects.PostID) (*entities.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p, ok := r.posts[id.String()]; ok {
		copy := *p
		return &copy, nil
	}
	return nil, domainerrors.ErrNotFound
}

func (r *PostRepository) FindBySlug(_ context.Context, slug valueobjects.PostSlug) (*entities.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.posts {
		if p.Slug().Equal(slug) {
			copy := *p
			return &copy, nil
		}
	}
	return nil, domainerrors.ErrNotFound
}

func (r *PostRepository) FindPublishedBySlug(ctx context.Context, slug valueobjects.PostSlug) (*entities.Post, error) {
	p, err := r.FindBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if !p.IsPublished() {
		return nil, domainerrors.ErrNotFound
	}
	return p, nil
}

func (r *PostRepository) ListPublished(ctx context.Context, page valueobjects.Pagination) ([]entities.Post, error) {
	return r.list(ctx, page, func(p *entities.Post) bool { return p.IsPublished() })
}

func (r *PostRepository) ListAll(ctx context.Context, page valueobjects.Pagination) ([]entities.Post, error) {
	return r.list(ctx, page, func(p *entities.Post) bool { return true })
}

func (r *PostRepository) ListPublishedByTagSlug(ctx context.Context, slug valueobjects.TagSlug, page valueobjects.Pagination) ([]entities.Post, error) {
	return r.list(ctx, page, func(p *entities.Post) bool { return p.IsPublished() })
}

func (r *PostRepository) ListPublishedRelated(ctx context.Context, id valueobjects.PostID, limit int) ([]entities.Post, error) {
	posts, err := r.list(ctx, valueobjects.Pagination{Page: 1, PageSize: 100}, func(p *entities.Post) bool {
		return p.IsPublished() && !p.ID().Equal(id)
	})
	if err != nil {
		return nil, err
	}
	if len(posts) > limit {
		posts = posts[:limit]
	}
	return posts, nil
}

func (r *PostRepository) ExistsBySlug(_ context.Context, slug valueobjects.PostSlug) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.posts {
		if p.Slug().Equal(slug) {
			return true, nil
		}
	}
	return false, nil
}

func (r *PostRepository) Delete(_ context.Context, id valueobjects.PostID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.posts, id.String())
	return nil
}

func (r *PostRepository) list(_ context.Context, page valueobjects.Pagination, accept func(*entities.Post) bool) ([]entities.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]entities.Post, 0, len(r.posts))
	for _, p := range r.posts {
		if accept(p) {
			copy := *p
			out = append(out, copy)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt().After(out[j].CreatedAt()) })
	start := page.Offset()
	if start >= len(out) {
		return []entities.Post{}, nil
	}
	end := start + page.Limit()
	if end > len(out) {
		end = len(out)
	}
	return out[start:end], nil
}

type CommentRepository struct {
	mu       sync.Mutex
	comments map[string]*entities.Comment
}

func NewCommentRepository() *CommentRepository {
	return &CommentRepository{comments: make(map[string]*entities.Comment)}
}

func (r *CommentRepository) Save(_ context.Context, comment *entities.Comment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copy := *comment
	r.comments[comment.ID().String()] = &copy
	return nil
}

func (r *CommentRepository) FindByID(_ context.Context, id valueobjects.CommentID) (*entities.Comment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c, ok := r.comments[id.String()]; ok {
		copy := *c
		return &copy, nil
	}
	return nil, domainerrors.ErrNotFound
}

func (r *CommentRepository) ListApprovedByPost(ctx context.Context, postID valueobjects.PostID, page valueobjects.Pagination) ([]entities.Comment, error) {
	return r.list(ctx, page, func(c *entities.Comment) bool {
		return c.IsPublic() && c.PostID().Equal(postID)
	})
}

func (r *CommentRepository) ListPending(ctx context.Context, page valueobjects.Pagination) ([]entities.Comment, error) {
	return r.list(ctx, page, func(c *entities.Comment) bool {
		return c.Status() == valueobjects.CommentPending
	})
}

func (r *CommentRepository) CountPending(ctx context.Context) (int, error) {
	comments, err := r.list(ctx, valueobjects.Pagination{Page: 1, PageSize: 1000}, func(c *entities.Comment) bool {
		return c.Status() == valueobjects.CommentPending
	})
	return len(comments), err
}

func (r *CommentRepository) Delete(_ context.Context, id valueobjects.CommentID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.comments, id.String())
	return nil
}

func (r *CommentRepository) list(_ context.Context, page valueobjects.Pagination, accept func(*entities.Comment) bool) ([]entities.Comment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]entities.Comment, 0, len(r.comments))
	for _, c := range r.comments {
		if accept(c) {
			copy := *c
			out = append(out, copy)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt().Before(out[j].CreatedAt()) })
	start := page.Offset()
	if start >= len(out) {
		return []entities.Comment{}, nil
	}
	end := start + page.Limit()
	if end > len(out) {
		end = len(out)
	}
	return out[start:end], nil
}

// Hasher is a reversible fake used only by tests.
type Hasher struct{}

func (Hasher) Hash(_ context.Context, plaintext string) (string, error) {
	return "hash:" + plaintext, nil
}

func (Hasher) Verify(_ context.Context, hash, plaintext string) (bool, error) {
	return hash == "hash:"+plaintext, nil
}

// Renderer returns predictable HTML without applying a real parser.
type Renderer struct{}

func (Renderer) Render(source string) (string, error) {
	return "<article>" + source + "</article>", nil
}

// Validator accepts any non-empty byte slice and reports the png extension.
type Validator struct{}

func (Validator) Validate(data []byte) (string, error) {
	if len(data) == 0 {
		return "", domainerrors.NewValidationError("cover", "is empty")
	}
	return "png", nil
}

// Storage keeps uploads in memory.
type Storage struct {
	mu      sync.Mutex
	items   map[string][]byte
	counter int
}

func NewStorage() *Storage { return &Storage{items: make(map[string][]byte)} }

func (s *Storage) Put(_ context.Context, data []byte, extension string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counter++
	reference := "/uploads/fake-" + strconv.Itoa(s.counter) + "." + extension
	s.items[reference] = data
	return reference, nil
}

func (s *Storage) Delete(_ context.Context, reference string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, reference)
	return nil
}
