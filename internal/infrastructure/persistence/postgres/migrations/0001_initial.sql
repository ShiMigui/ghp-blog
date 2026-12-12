-- +goose Up
CREATE TABLE users (
    id            UUID PRIMARY KEY,
    username      VARCHAR(32) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE posts (
    id              UUID PRIMARY KEY,
    author_id       UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    title           VARCHAR(200) NOT NULL,
    slug            VARCHAR(200) NOT NULL UNIQUE,
    excerpt         VARCHAR(300) NOT NULL DEFAULT '',
    content_markdown TEXT NOT NULL,
    cover_image     TEXT,
    status          VARCHAR(20) NOT NULL CHECK (status IN ('DRAFT', 'PUBLISHED')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at    TIMESTAMPTZ,
    CONSTRAINT posts_publication_dates CHECK (
        (status = 'PUBLISHED' AND published_at IS NOT NULL) OR
        (status = 'DRAFT' AND published_at IS NULL)
    )
);

CREATE TABLE tags (
    id         UUID PRIMARY KEY,
    name       VARCHAR(50) NOT NULL,
    slug       VARCHAR(200) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE post_tags (
    post_id UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    tag_id  UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, tag_id)
);

CREATE TABLE comments (
    id         UUID PRIMARY KEY,
    post_id    UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    author_name VARCHAR(80) NOT NULL,
    content    TEXT NOT NULL,
    status     VARCHAR(20) NOT NULL CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    id         TEXT PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX posts_public_listing_idx ON posts (status, published_at DESC);
CREATE INDEX posts_author_idx ON posts (author_id);
CREATE INDEX post_tags_tag_idx ON post_tags (tag_id, post_id);
CREATE INDEX comments_post_approved_idx ON comments (post_id, status, created_at);
CREATE INDEX comments_moderation_idx ON comments (status, created_at);
CREATE INDEX sessions_expiry_idx ON sessions (expires_at);

-- +goose Down
DROP INDEX IF EXISTS sessions_expiry_idx;
DROP INDEX IF EXISTS comments_moderation_idx;
DROP INDEX IF EXISTS comments_post_approved_idx;
DROP INDEX IF EXISTS post_tags_tag_idx;
DROP INDEX IF EXISTS posts_author_idx;
DROP INDEX IF EXISTS posts_public_listing_idx;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS post_tags;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS users;
