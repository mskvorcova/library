package controller

import (
	"context"

	"go.uber.org/zap"

	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *implementation) UpdateBook(ctx context.Context, req *library.UpdateBookRequest) (*library.UpdateBookResponse, error) {
	i.logger.Info("received the request to update book ",
		zap.String("new name", req.GetName()),
		zap.Strings("new authors IDs", req.GetAuthorIds()))

	if err := req.ValidateAll(); err != nil {
		i.logger.Error("invalid book arguments for updating", zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	err := i.booksUseCase.UpdateBook(ctx, req.GetId(), req.GetName(), req.GetAuthorIds())

	if err != nil {
		return nil, i.convertErr(err)
	}

	return &library.UpdateBookResponse{}, nil
}
