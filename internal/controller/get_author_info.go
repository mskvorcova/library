package controller

import (
	"context"

	"go.uber.org/zap"

	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *implementation) GetAuthorInfo(ctx context.Context, req *library.GetAuthorInfoRequest) (*library.GetAuthorInfoResponse, error) {
	i.logger.Info("received request to get author info", zap.String("authorID", req.GetId()))
	if err := req.ValidateAll(); err != nil {
		i.logger.Error("invalid request parameters for getting author info", zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	author, err := i.authorUseCase.GetAuthor(ctx, req.GetId())

	if err != nil {
		i.logger.Error("failed to fetch author info", zap.Error(err))
		return nil, i.convertErr(err)
	}

	i.logger.Info("successfully retrieved author info", zap.String("author_name", author.GetName()))

	return author, nil
}
