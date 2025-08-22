-- +goose Up
CREATE INDEX idx_author_book_ids ON author_book(book_id);

-- +goose Down
DROP INDEX IF EXISTS idx_author_book_ids;
