// Package valueobjects contains immutable domain values with validation.
package valueobjects

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// entityID is the shared representation behind every aggregate identifier.
// It is intentionally unexported: each aggregate gets a distinct Go type so
// identifiers cannot be mixed accidentally.
type entityID struct {
	value string
}

func newEntityID() entityID {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand failures are fatal for identifier generation; callers
		// never receive an empty identifier silently.
		panic(fmt.Sprintf("valueobjects: cannot generate identifier: %v", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10xx
	encoded := hex.EncodeToString(b[:])
	value := fmt.Sprintf("%s-%s-%s-%s-%s",
		encoded[0:8], encoded[8:12], encoded[12:16], encoded[16:20], encoded[20:32])
	return entityID{value: value}
}

func parseEntityID(field, s string) (entityID, error) {
	if !uuidPattern.MatchString(s) {
		return entityID{}, domainerrors.NewValidationError(field, "must be a valid identifier")
	}
	return entityID{value: s}, nil
}

func (id entityID) String() string { return id.value }

func (id entityID) IsZero() bool { return id.value == "" }

func (id entityID) Equal(other entityID) bool { return id.value == other.value }

// UserID identifies a User aggregate.
type UserID struct{ entityID }

func NewUserID() UserID { return UserID{newEntityID()} }

func ParseUserID(s string) (UserID, error) {
	id, err := parseEntityID("user_id", s)
	return UserID{id}, err
}

func (id UserID) String() string { return id.entityID.String() }
func (id UserID) IsZero() bool   { return id.entityID.IsZero() }
func (id UserID) Equal(o UserID) bool {
	return id.entityID.Equal(o.entityID)
}

// PostID identifies a Post aggregate.
type PostID struct{ entityID }

func NewPostID() PostID { return PostID{newEntityID()} }

func ParsePostID(s string) (PostID, error) {
	id, err := parseEntityID("post_id", s)
	return PostID{id}, err
}

func (id PostID) String() string { return id.entityID.String() }
func (id PostID) IsZero() bool   { return id.entityID.IsZero() }
func (id PostID) Equal(o PostID) bool {
	return id.entityID.Equal(o.entityID)
}

// TagID identifies a Tag aggregate.
type TagID struct{ entityID }

func NewTagID() TagID { return TagID{newEntityID()} }

func ParseTagID(s string) (TagID, error) {
	id, err := parseEntityID("tag_id", s)
	return TagID{id}, err
}

func (id TagID) String() string { return id.entityID.String() }
func (id TagID) IsZero() bool   { return id.entityID.IsZero() }
func (id TagID) Equal(o TagID) bool {
	return id.entityID.Equal(o.entityID)
}

// CommentID identifies a Comment aggregate.
type CommentID struct{ entityID }

func NewCommentID() CommentID { return CommentID{newEntityID()} }

func ParseCommentID(s string) (CommentID, error) {
	id, err := parseEntityID("comment_id", s)
	return CommentID{id}, err
}

func (id CommentID) String() string { return id.entityID.String() }
func (id CommentID) IsZero() bool   { return id.entityID.IsZero() }
func (id CommentID) Equal(o CommentID) bool {
	return id.entityID.Equal(o.entityID)
}
