package controller

import (
	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *implementation) GetAuthorBooks(req *library.GetAuthorBooksRequest, stream library.Library_GetAuthorBooksServer) error {
	i.logger.Info("received request to get books by author", zap.String("authorID", req.GetAuthorId()))

	if err := req.ValidateAll(); err != nil {
		i.logger.Error("invalid request parameters for getting author books", zap.Error(err))
		return status.Error(codes.InvalidArgument, err.Error())
	}

	books, err := i.booksUseCase.GetBooksByAuthor(stream.Context(), req.GetAuthorId())

	if err != nil {
		i.logger.Error("failed to fetch books for author", zap.Error(err))
		return i.convertErr(err)
	}

	i.logger.Info("successfully retrieved books")

	for _, book := range books {
		i.logger.Debug("streaming book", zap.String("bookID", book.ID), zap.String("book_name", book.Name))
		if err2 := stream.Send(&library.Book{
			Id:        book.ID,
			Name:      book.Name,
			AuthorIds: book.AuthorIDs,
		}); err2 != nil {
			i.logger.Error("failed to send book in stream", zap.Error(err))
			return i.convertErr(err)
		}
	}
	i.logger.Info("finished streaming books successfully")
	return nil
}
