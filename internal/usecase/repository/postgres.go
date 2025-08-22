package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/itmo-org/ctgo-database-mskvorcova/internal/entity"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ BooksRepository = (*postgresRepository)(nil)
var _ AuthorRepository = (*postgresRepository)(nil)

type postgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *postgresRepository {
	return &postgresRepository{
		db: db,
	}
}

func (p *postgresRepository) CreateBook(ctx context.Context, book entity.Book) (resBook entity.Book, txErr error) {
	var tx pgx.Tx
	var err error

	if tx, err = extractTx(ctx); err != nil {
		tx, err = p.db.Begin(ctx)
		if err != nil {
			return entity.Book{}, err
		}
		defer func(tx pgx.Tx, ctx context.Context) {
			if txErr != nil {
				_ = tx.Rollback(ctx)
			} else {
				_ = tx.Commit(ctx)
			}
		}(tx, ctx)
	}

	const queryBook = `
		INSERT INTO book (name)
		VALUES ($1)
		RETURNING id, created_at, updated_at
	`

	result := entity.Book{
		Name:      book.Name,
		AuthorIDs: book.AuthorIDs,
	}

	err = tx.QueryRow(ctx, queryBook, book.Name).
		Scan(&result.ID, &result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		return entity.Book{}, err
	}

	const queryAuthorBooks = `
		INSERT INTO author_book (author_id, book_id)
		VALUES ($1, $2)
	`
	for _, authorID := range book.AuthorIDs {
		_, err = tx.Exec(ctx, queryAuthorBooks, authorID, result.ID)
		if err != nil {
			return entity.Book{}, entity.ErrAuthorNotFound
		}
	}

	return result, nil
}

func (p *postgresRepository) CreateAuthor(ctx context.Context, author entity.Author) (res entity.Author, txErr error) {
	var tx pgx.Tx
	var err error

	if tx, err = extractTx(ctx); err != nil {
		tx, err = p.db.Begin(ctx)
		if err != nil {
			return entity.Author{}, err
		}
		defer func(tx pgx.Tx, ctx context.Context) {
			if txErr != nil {
				_ = tx.Rollback(ctx)
			} else {
				_ = tx.Commit(ctx)
			}
		}(tx, ctx)
	}

	const queryInsert = `
		INSERT INTO author (name)
		VALUES ($1)
		RETURNING id, created_at, updated_at
	`

	result := entity.Author{
		Name: author.Name,
	}

	err = tx.QueryRow(ctx, queryInsert, author.Name).
		Scan(&result.ID, &result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		return entity.Author{}, err
	}

	return result, nil
}

func (p *postgresRepository) GetBook(ctx context.Context, bookID string) (entity.Book, error) {
	const query = `
	SELECT b.id, b.name, b.created_at, b.updated_at, ab.author_id
	FROM book b
	LEFT JOIN author_book ab ON b.id = ab.book_id
	WHERE b.id = $1
	`

	var book entity.Book

	rows, err := p.db.Query(ctx, query, bookID)
	if err != nil {
		return entity.Book{}, err
	}
	defer rows.Close()

	if !rows.Next() {
		if err = rows.Err(); err != nil {
			return entity.Book{}, err
		}
		return entity.Book{}, entity.ErrBookNotFound
	}

	var authorID sql.NullString
	err = rows.Scan(&book.ID, &book.Name, &book.CreatedAt, &book.UpdatedAt, &authorID)
	if err != nil {
		return entity.Book{}, err
	}

	if authorID.Valid {
		book.AuthorIDs = append(book.AuthorIDs, authorID.String)
	}

	for rows.Next() {
		err := rows.Scan(&book.ID, &book.Name, &book.CreatedAt, &book.UpdatedAt, &authorID)
		if err != nil {
			return entity.Book{}, err
		}

		if authorID.Valid {
			book.AuthorIDs = append(book.AuthorIDs, authorID.String)
		}
	}

	if err := rows.Err(); err != nil {
		return entity.Book{}, err
	}

	return book, nil
}

func (p *postgresRepository) GetAuthor(ctx context.Context, authorID string) (entity.Author, error) {
	const query = `
	SELECT id, name, created_at , updated_at
	FROM author
	WHERE id = $1
	`

	var author entity.Author

	err := p.db.QueryRow(ctx, query, authorID).
		Scan(&author.ID, &author.Name, &author.CreatedAt, &author.UpdatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return entity.Author{}, entity.ErrAuthorNotFound
	}

	if err != nil {
		return entity.Author{}, err
	}

	return author, nil
}

func (p *postgresRepository) GetBooksByAuthor(ctx context.Context, authorID string) ([]entity.Book, error) {
	const query = `SELECT book_id FROM author_book WHERE author_id = $1`

	rows, err := p.db.Query(ctx, query, authorID)
	if err != nil {
		return []entity.Book{}, entity.ErrBookNotFound
	}
	defer rows.Close()

	var bookIDs []string
	for rows.Next() {
		var bookID string
		if err := rows.Scan(&bookID); err != nil {
			return []entity.Book{}, err
		}
		bookIDs = append(bookIDs, bookID)
	}

	if err := rows.Err(); err != nil {
		return []entity.Book{}, err
	}

	books := make([]entity.Book, 0, len(bookIDs))
	for _, bookID := range bookIDs {
		book, err := p.GetBook(ctx, bookID)
		if err != nil {
			if errors.Is(err, entity.ErrBookNotFound) {
				continue
			}
			return nil, err
		}
		books = append(books, book)
	}

	return books, nil
}

func (p *postgresRepository) UpdateBook(ctx context.Context, bookID string, newName string, authorIDs []string) (txErr error) {
	var tx pgx.Tx
	var err error

	if tx, err = extractTx(ctx); err != nil {
		tx, err = p.db.Begin(ctx)
		if err != nil {
			return err
		}
		defer func(tx pgx.Tx, ctx context.Context) {
			if txErr != nil {
				_ = tx.Rollback(ctx)
			} else {
				_ = tx.Commit(ctx)
			}
		}(tx, ctx)
	}

	const queryUpdateBook = `
        UPDATE book 
        SET name = $2, updated_at = NOW() 
        WHERE id = $1 
        RETURNING id
    `
	var updatedBookID string
	err = tx.QueryRow(ctx, queryUpdateBook, bookID, newName).Scan(&updatedBookID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.ErrBookNotFound
		}
		return err
	}

	const queryDeleteAuthorBooks = `DELETE FROM author_book WHERE book_id = $1`
	_, err = tx.Exec(ctx, queryDeleteAuthorBooks, bookID)
	if err != nil {
		return err
	}

	rows := make([][]any, 0, len(authorIDs))
	for _, authorID := range authorIDs {
		rows = append(rows, []any{authorID, updatedBookID})
	}

	_, err = tx.CopyFrom(
		ctx,
		pgx.Identifier{"author_book"},
		[]string{"author_id", "book_id"},
		pgx.CopyFromRows(rows),
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return entity.ErrAuthorNotFound
		}
		return err
	}

	return nil
}

func (p *postgresRepository) UpdateAuthor(ctx context.Context, authorID string, newName string) (txErr error) {
	var tx pgx.Tx
	var err error

	if tx, err = extractTx(ctx); err != nil {
		tx, err = p.db.Begin(ctx)
		if err != nil {
			return err
		}
		defer func(tx pgx.Tx, ctx context.Context) {
			if txErr != nil {
				_ = tx.Rollback(ctx)
			} else {
				_ = tx.Commit(ctx)
			}
		}(tx, ctx)
	}

	const queryUpdateAuthor = `
    UPDATE author
    SET name = $2, updated_at = NOW()
    WHERE id = $1
    RETURNING id, name, updated_at
    `

	var updatedAuthor entity.Author

	err = tx.QueryRow(ctx, queryUpdateAuthor, authorID, newName).Scan(&updatedAuthor.ID, &updatedAuthor.Name, &updatedAuthor.UpdatedAt)
	if err != nil {
		return err
	}

	return nil
}
