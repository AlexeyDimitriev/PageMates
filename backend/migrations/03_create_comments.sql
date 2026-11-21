-- +goose Up
CREATE TABLE comments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    thread_id uuid NOT NULL REFERENCES threads(id),
    author_id uuid NOT NULL REFERENCES users(id),
    body text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT comments_body_valid CHECK (
        char_length(body) BETWEEN 1 AND 10000 AND body ~ '[^[:space:]]'
    )
);
CREATE INDEX comments_thread_page_idx ON comments (thread_id, created_at, id);
CREATE INDEX comments_author_id_idx ON comments (author_id);

-- +goose Down
DROP TABLE comments;
