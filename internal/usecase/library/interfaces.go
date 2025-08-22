package library

import (
	"context"

	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"

	"github.com/itmo-org/ctgo-database-mskvorcova/internal/entity"
	"github.com/itmo-org/ctgo-database-mskvorcova/internal/usecase/repository"
	"go.uber.org/zap"
)

//go:generate ../../../bin/mockgen -source=interfaces.go -destination=../../usecase/library/mocks/library_mock.go -package=mocks

type (
	AuthorUseCase interface {
		RegisterAuthor(ctx context.Context, authorName string) (*library.RegisterAuthorResponse, error)
		UpdateAuthor(ctx context.Context, authorID string, newName string) error
		GetAuthor(cts context.Context, authorID string) (*library.GetAuthorInfoResponse, error)
	}

	BooksUseCase interface {
		RegisterBook(ctx context.Context, name string, authorIDs []string) (*library.AddBookResponse, error)
		GetBook(ctx context.Context, bookID string) (*library.GetBookInfoResponse, error)
		GetBooksByAuthor(ctx context.Context, authorID string) ([]entity.Book, error)
		UpdateBook(ctx context.Context, bookID string, newName string, newAuthors []string) error
	}
)

var _ AuthorUseCase = (*libraryImpl)(nil)
var _ BooksUseCase = (*libraryImpl)(nil)

type libraryImpl struct {
	logger           *zap.Logger
	authorRepository repository.AuthorRepository
	booksRepository  repository.BooksRepository
	outboxRepository repository.OutboxRepository
	transactor       repository.Transactor
}

func New(
	logger *zap.Logger,
	authorRepository repository.AuthorRepository,
	booksRepository repository.BooksRepository,
	outboxRepository repository.OutboxRepository,
	transactor repository.Transactor,
) *libraryImpl {
	return &libraryImpl{
		logger:           logger,
		authorRepository: authorRepository,
		booksRepository:  booksRepository,
		outboxRepository: outboxRepository,
		transactor:       transactor,
	}
}
