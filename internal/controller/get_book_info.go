package controller

import (
	"context"

	"go.uber.org/zap"

	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *implementation) GetBookInfo(ctx context.Context, req *library.GetBookInfoRequest) (*library.GetBookInfoResponse, error) {
	i.logger.Info("received request to get book info", zap.String("bookID", req.GetId()))

	if err := req.ValidateAll(); err != nil {
		i.logger.Error("invalid request parameters for getting book info", zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	book, err := i.booksUseCase.GetBook(ctx, req.GetId())

	if err != nil {
		i.logger.Error("failed to execute request", zap.Error(err))
		return book, i.convertErr(err)
	}

	i.logger.Info("successfully retrieved book info", zap.String("book name", book.GetBook().GetName()))

	return book, nil
}
