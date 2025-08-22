package controller

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.uber.org/zap"

	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"
)

func (i *implementation) AddBook(ctx context.Context, req *library.AddBookRequest) (*library.AddBookResponse, error) {
	i.logger.Info("received the request to add new book ",
		zap.String("name", req.GetName()),
		zap.Strings("authors IDs", req.GetAuthorIds()))

	if err := req.ValidateAll(); err != nil {
		i.logger.Error("invalid book arguments for adding a new book", zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	book, err := i.booksUseCase.RegisterBook(ctx, req.GetName(), req.GetAuthorIds())

	if err != nil {
		i.logger.Error("failed to execute request", zap.Error(err))
		return nil, i.convertErr(err)
	}
	i.logger.Info("book was successfully added to the database")

	return book, nil
}
