package controller

import (
	"context"

	"go.uber.org/zap"

	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *implementation) ChangeAuthorInfo(ctx context.Context, req *library.ChangeAuthorInfoRequest) (*library.ChangeAuthorInfoResponse, error) {
	i.logger.Info("received request to change author info",
		zap.String("authorID", req.GetId()),
		zap.String("new_name", req.GetName()))

	if err := req.ValidateAll(); err != nil {
		i.logger.Error("invalid author info for changing author info", zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	err := i.authorUseCase.UpdateAuthor(ctx, req.GetId(), req.GetName())

	if err != nil {
		i.logger.Error("failed to execute request")
		return nil, i.convertErr(err)
	}

	i.logger.Info("author info successfully updated",
		zap.String("authorID", req.GetId()),
		zap.String("new_name", req.GetName()))

	return &library.ChangeAuthorInfoResponse{}, nil
}
