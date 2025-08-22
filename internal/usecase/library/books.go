package library

import (
	"context"
	"encoding/json"

	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"
	"github.com/itmo-org/ctgo-database-mskvorcova/internal/usecase/repository"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/pkg/errors"

	"github.com/itmo-org/ctgo-database-mskvorcova/internal/entity"
)

func (l *libraryImpl) RegisterBook(ctx context.Context, name string, authorIDs []string) (*library.AddBookResponse, error) {
	var book entity.Book

	err := l.transactor.WithTx(ctx, func(ctx context.Context) error {
		var txErr error
		book, txErr = l.booksRepository.CreateBook(ctx, entity.Book{
			Name:      name,
			AuthorIDs: authorIDs,
		})

		if txErr != nil {
			return txErr
		}

		serialized, txErr := json.Marshal(book)

		if txErr != nil {
			return txErr
		}

		idempotencyKey := repository.OutboxKindBook.String() + "_" + book.ID
		txErr = l.outboxRepository.SendMessage(ctx, idempotencyKey, repository.OutboxKindBook, serialized)

		if txErr != nil {
			return txErr
		}

		return nil
	})

	if err != nil {
		l.logger.Error("couldn't register book")
		return nil, err
	}

	return &library.AddBookResponse{
		Book: &library.Book{
			Id:        book.ID,
			Name:      book.Name,
			AuthorIds: book.AuthorIDs,
			CreatedAt: timestamppb.New(book.CreatedAt),
			UpdatedAt: timestamppb.New(book.UpdatedAt),
		},
	}, nil
}

func (l *libraryImpl) GetBook(ctx context.Context, bookID string) (*library.GetBookInfoResponse, error) {
	book, err := l.booksRepository.GetBook(ctx, bookID)
	if err != nil {
		l.logger.Error("book not found")
		return &library.GetBookInfoResponse{
			Book: &library.Book{},
		}, err
	}

	return &library.GetBookInfoResponse{
		Book: &library.Book{
			Id:        book.ID,
			Name:      book.Name,
			AuthorIds: book.AuthorIDs,
			CreatedAt: timestamppb.New(book.CreatedAt),
			UpdatedAt: timestamppb.New(book.UpdatedAt),
		},
	}, nil
}

func (l *libraryImpl) GetBooksByAuthor(ctx context.Context, authorID string) ([]entity.Book, error) {
	books, err := l.booksRepository.GetBooksByAuthor(ctx, authorID)

	if err != nil {
		switch {
		case errors.Is(err, entity.ErrBookNotFound):
			l.logger.Error("this author has no books")
		case errors.Is(err, entity.ErrAuthorNotFound):
			l.logger.Error("this author doesn't exist")
		default:
			l.logger.Error("failed to get books by author")
		}
		return []entity.Book{}, err
	}

	return books, nil
}

func (l *libraryImpl) UpdateBook(ctx context.Context, bookID string, newName string, newAuthors []string) error {
	var updatedBook entity.Book

	err := l.transactor.WithTx(ctx, func(ctx context.Context) error {
		var txErr error
		txErr = l.booksRepository.UpdateBook(ctx, bookID, newName, newAuthors)

		if txErr != nil {
			return txErr
		}

		serialized, txErr := json.Marshal(updatedBook)
		if txErr != nil {
			return txErr
		}

		idempotencyKey := "updated_" + repository.OutboxKindBook.String() + "_" + updatedBook.ID
		txErr = l.outboxRepository.SendMessage(ctx, idempotencyKey, repository.OutboxKindBook, serialized)
		if txErr != nil {
			return txErr
		}

		return nil
	})

	if err != nil {
		switch {
		case errors.Is(err, entity.ErrBookNotFound):
			l.logger.Error("this book doesn't exist")
		case errors.Is(err, entity.ErrAuthorNotFound):
			l.logger.Error("new author doesn't exist")
		default:
			l.logger.Error("failed to update book")
		}
		return err
	}

	return nil
}
