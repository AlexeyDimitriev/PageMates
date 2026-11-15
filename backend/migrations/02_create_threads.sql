-- +goose Up
CREATE TABLE threads (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id uuid NOT NULL REFERENCES users(id),
    book_title text NOT NULL,
    book_author text NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    total_pages integer NOT NULL,
    required_pages integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT threads_book_title_valid CHECK (
        char_length(book_title) BETWEEN 1 AND 300 AND book_title ~ '[^[:space:]]'
    ),
    CONSTRAINT threads_book_author_valid CHECK (
        char_length(book_author) BETWEEN 1 AND 300 AND book_author ~ '[^[:space:]]'
    ),
    CONSTRAINT threads_title_valid CHECK (
        char_length(title) BETWEEN 1 AND 200 AND title ~ '[^[:space:]]'
    ),
    CONSTRAINT threads_body_valid CHECK (
        char_length(body) BETWEEN 1 AND 10000 AND body ~ '[^[:space:]]'
    ),
    CONSTRAINT threads_total_pages_positive CHECK (total_pages > 0),
    CONSTRAINT threads_required_pages_range CHECK (required_pages BETWEEN 0 AND total_pages)
);

CREATE INDEX threads_author_id_idx ON threads (author_id);

-- +goose Down
DROP TABLE threads;
