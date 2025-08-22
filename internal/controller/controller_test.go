package controller

import (
	"context"
	"testing"

	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"
	"github.com/itmo-org/ctgo-database-mskvorcova/internal/entity"
	"github.com/itmo-org/ctgo-database-mskvorcova/internal/usecase/library/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const authorID = "73d1256c-9325-4611-b895-a858f7f74c86"
const bookID = "73d1256c-9325-4611-b895-a858f7f74c85"

func TestController(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	ctx := context.Background()
	logger := zap.NewNop()

	t.Run("create author", func(t *testing.T) {
		t.Parallel()

		validReq := &library.RegisterAuthorRequest{Name: "author"}
		invalidReq := &library.RegisterAuthorRequest{}

		authorUseCase := mocks.NewMockAuthorUseCase(ctrl)
		controller := New(logger, nil, authorUseCase)

		t.Run("success", func(t *testing.T) {
			authorUseCase.EXPECT().
				RegisterAuthor(ctx, "author").
				Return(&library.RegisterAuthorResponse{Id: authorID}, nil)

			resp, err := controller.RegisterAuthor(ctx, validReq)
			require.NoError(t, err)
			assert.Equal(t, authorID, resp.GetId())
		})

		t.Run("invalid request", func(t *testing.T) {
			_, err := controller.RegisterAuthor(ctx, invalidReq)
			require.Error(t, err)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
		})

		t.Run("use case error", func(t *testing.T) {
			authorUseCase.EXPECT().
				RegisterAuthor(ctx, "author").
				Return(nil, entity.ErrAuthorAlreadyExists)

			_, err := controller.RegisterAuthor(ctx, validReq)
			require.Error(t, err)
			assert.Equal(t, codes.AlreadyExists, status.Code(err))
		})
	})

	t.Run("change author info", func(t *testing.T) {
		t.Parallel()

		validReq := &library.ChangeAuthorInfoRequest{Id: authorID, Name: "New Author"}
		invalidReq := &library.ChangeAuthorInfoRequest{}

		authorUseCase := mocks.NewMockAuthorUseCase(ctrl)
		bookUseCase := mocks.NewMockBooksUseCase(ctrl)
		controller := New(logger, bookUseCase, authorUseCase)

		t.Run("success", func(t *testing.T) {
			authorUseCase.EXPECT().
				UpdateAuthor(ctx, authorID, "New Author").
				Return(nil)

			_, err := controller.ChangeAuthorInfo(ctx, validReq)
			require.NoError(t, err)
		})

		t.Run("invalid request", func(t *testing.T) {
			_, err := controller.ChangeAuthorInfo(ctx, invalidReq)
			require.Error(t, err)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
		})

		t.Run("use case error", func(t *testing.T) {
			authorUseCase.EXPECT().
				UpdateAuthor(ctx, authorID, "New Author").
				Return(entity.ErrAuthorNotFound)

			_, err := controller.ChangeAuthorInfo(ctx, validReq)
			require.Error(t, err)
			assert.Equal(t, codes.NotFound, status.Code(err))
		})
	})

	t.Run("get author info", func(t *testing.T) {
		t.Parallel()

		validReq := &library.GetAuthorInfoRequest{Id: authorID}
		invalidReq := &library.GetAuthorInfoRequest{}

		authorUseCase := mocks.NewMockAuthorUseCase(ctrl)
		bookUseCase := mocks.NewMockBooksUseCase(ctrl)
		controller := New(logger, bookUseCase, authorUseCase)

		t.Run("success", func(t *testing.T) {
			authorUseCase.EXPECT().
				GetAuthor(ctx, authorID).
				Return(&library.GetAuthorInfoResponse{Id: authorID, Name: "Author"}, nil)

			resp, err := controller.GetAuthorInfo(ctx, validReq)
			require.NoError(t, err)
			assert.Equal(t, authorID, resp.GetId())
		})

		t.Run("invalid request", func(t *testing.T) {
			_, err := controller.GetAuthorInfo(ctx, invalidReq)
			require.Error(t, err)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
		})

		t.Run("not found", func(t *testing.T) {
			authorUseCase.EXPECT().
				GetAuthor(ctx, authorID).
				Return(nil, entity.ErrAuthorNotFound)

			_, err := controller.GetAuthorInfo(ctx, validReq)
			require.Error(t, err)
			assert.Equal(t, codes.NotFound, status.Code(err))
		})
	})

	t.Run("add book", func(t *testing.T) {
		t.Parallel()

		validReq := &library.AddBookRequest{Name: "book", AuthorIds: []string{authorID}}
		invalidReq := &library.AddBookRequest{}

		bookUseCase := mocks.NewMockBooksUseCase(ctrl)
		authorUseCase := mocks.NewMockAuthorUseCase(ctrl)
		controller := New(logger, bookUseCase, authorUseCase)

		t.Run("success", func(t *testing.T) {
			bookUseCase.EXPECT().
				RegisterBook(ctx, "book", []string{authorID}).
				Return(&library.AddBookResponse{Book: &library.Book{Id: bookID, Name: "book"}}, nil)

			resp, err := controller.AddBook(ctx, validReq)
			require.NoError(t, err)
			assert.Equal(t, bookID, resp.GetBook().GetId())
		})

		t.Run("invalid request", func(t *testing.T) {
			_, err := controller.AddBook(ctx, invalidReq)
			require.Error(t, err)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
		})

		t.Run("use case error", func(t *testing.T) {
			bookUseCase.EXPECT().
				RegisterBook(ctx, "book", []string{authorID}).
				Return(nil, entity.ErrBookAlreadyExists)

			_, err := controller.AddBook(ctx, validReq)
			require.Error(t, err)
			assert.Equal(t, codes.AlreadyExists, status.Code(err))
		})
	})

	t.Run("get book info", func(t *testing.T) {
		t.Parallel()

		validReq := &library.GetBookInfoRequest{Id: bookID}
		invalidReq := &library.GetBookInfoRequest{}

		bookUseCase := mocks.NewMockBooksUseCase(ctrl)
		authorUseCase := mocks.NewMockAuthorUseCase(ctrl)
		controller := New(logger, bookUseCase, authorUseCase)

		t.Run("success", func(t *testing.T) {
			bookUseCase.EXPECT().
				GetBook(ctx, bookID).
				Return(&library.GetBookInfoResponse{Book: &library.Book{Id: bookID, Name: "Book"}}, nil)

			resp, err := controller.GetBookInfo(ctx, validReq)
			require.NoError(t, err)
			assert.Equal(t, bookID, resp.GetBook().GetId())
		})

		t.Run("invalid request", func(t *testing.T) {
			_, err := controller.GetBookInfo(ctx, invalidReq)
			require.Error(t, err)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
		})

		t.Run("not found", func(t *testing.T) {
			bookUseCase.EXPECT().
				GetBook(ctx, bookID).
				Return(nil, entity.ErrBookNotFound)

			_, err := controller.GetBookInfo(ctx, validReq)
			require.Error(t, err)
			assert.Equal(t, codes.NotFound, status.Code(err))
		})
	})

	t.Run("update book", func(t *testing.T) {
		t.Parallel()

		validReq := &library.UpdateBookRequest{Id: bookID, Name: "new name", AuthorIds: []string{authorID}}
		invalidReq := &library.UpdateBookRequest{}

		bookUseCase := mocks.NewMockBooksUseCase(ctrl)
		controller := New(logger, bookUseCase, nil)

		t.Run("success", func(t *testing.T) {
			bookUseCase.EXPECT().
				UpdateBook(ctx, bookID, "new name", []string{authorID}).
				Return(nil)

			_, err := controller.UpdateBook(ctx, validReq)
			require.NoError(t, err)
		})

		t.Run("invalid request", func(t *testing.T) {
			_, err := controller.UpdateBook(ctx, invalidReq)
			require.Error(t, err)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
		})

		t.Run("use case error", func(t *testing.T) {
			bookUseCase.EXPECT().
				UpdateBook(ctx, bookID, "new name", []string{authorID}).
				Return(entity.ErrBookNotFound)

			_, err := controller.UpdateBook(ctx, validReq)
			require.Error(t, err)
			assert.Equal(t, codes.NotFound, status.Code(err))
		})
	})
}
