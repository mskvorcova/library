package controller

import (
	"context"

	"go.uber.org/zap"

	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *implementation) RegisterAuthor(ctx context.Context, req *library.RegisterAuthorRequest) (*library.RegisterAuthorResponse, error) {
	i.logger.Info("received the request to register new author",
		zap.String("name", req.GetName()))

	if err := req.ValidateAll(); err != nil {
		i.logger.Error("invalid name for author for registration", zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	author, err := i.authorUseCase.RegisterAuthor(ctx, req.GetName())

	if err != nil {
		i.logger.Error("registering author in the database ended up unsuccessfully", zap.Error(err))
		return nil, i.convertErr(err)
	}

	i.logger.Info("author was successfully registered in the database",
		zap.String("authorID", author.GetId()),
		zap.String("author name", req.GetName()))

	return author, nil
}
