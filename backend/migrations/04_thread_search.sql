-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;
CREATE INDEX threads_book_title_idx ON threads (lower(book_title));
CREATE INDEX threads_book_author_idx ON threads (lower(book_author));
CREATE INDEX threads_page_idx ON threads (created_at DESC, id DESC);

-- +goose Down
DROP INDEX threads_page_idx;
DROP INDEX threads_book_author_idx;
DROP INDEX threads_book_title_idx;
