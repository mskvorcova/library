package library

import (
	"context"
	"encoding/json"

	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"
	"github.com/pkg/errors"

	"github.com/itmo-org/ctgo-database-mskvorcova/internal/usecase/repository"

	"github.com/itmo-org/ctgo-database-mskvorcova/internal/entity"
)

func (l *libraryImpl) RegisterAuthor(ctx context.Context, authorName string) (*library.RegisterAuthorResponse, error) {
	var author entity.Author

	err := l.transactor.WithTx(ctx, func(ctx context.Context) error {
		var txErr error
		author, txErr = l.authorRepository.CreateAuthor(ctx, entity.Author{
			Name: authorName,
		})

		if txErr != nil {
			return txErr
		}

		serialized, txErr := json.Marshal(author)
		if txErr != nil {
			return txErr
		}

		idempotencyKey := repository.OutboxKindAuthor.String() + "_" + author.ID
		txErr = l.outboxRepository.SendMessage(ctx, idempotencyKey, repository.OutboxKindAuthor, serialized)
		if txErr != nil {
			return txErr
		}

		return nil
	})

	if err != nil {
		l.logger.Error("couldn't register author")
		return nil, err
	}

	return &library.RegisterAuthorResponse{
		Id: author.ID,
	}, nil
}

func (l *libraryImpl) UpdateAuthor(ctx context.Context, authorID string, newName string) error {
	var updatedAuthor entity.Author

	err := l.transactor.WithTx(ctx, func(ctx context.Context) error {
		var txErr error
		txErr = l.authorRepository.UpdateAuthor(ctx, authorID, newName)

		if txErr != nil {
			return txErr
		}

		serialized, txErr := json.Marshal(updatedAuthor)
		if txErr != nil {
			return txErr
		}

		idempotencyKey := "updated_" + repository.OutboxKindAuthor.String() + "_" + updatedAuthor.ID
		txErr = l.outboxRepository.SendMessage(ctx, idempotencyKey, repository.OutboxKindAuthor, serialized)
		if txErr != nil {
			return txErr
		}

		return nil
	})

	if err != nil {
		switch {
		case errors.Is(err, entity.ErrAuthorNotFound):
			l.logger.Error("new author doesn't exist")
		default:
			l.logger.Error("failed to update author")
		}
		return err
	}

	return nil
}

func (l *libraryImpl) GetAuthor(ctx context.Context, authorID string) (*library.GetAuthorInfoResponse, error) {
	author, err := l.authorRepository.GetAuthor(ctx, authorID)

	if err != nil {
		l.logger.Error("author not found")
		return nil, err
	}

	return &library.GetAuthorInfoResponse{
		Id:   author.ID,
		Name: author.Name,
	}, nil
}
