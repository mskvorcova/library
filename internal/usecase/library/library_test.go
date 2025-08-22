package library

import (
	"context"
	"testing"
	"time"

	"github.com/itmo-org/ctgo-database-mskvorcova/generated/api/library"
	"github.com/itmo-org/ctgo-database-mskvorcova/internal/usecase/repository"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/itmo-org/ctgo-database-mskvorcova/internal/entity"
	"github.com/itmo-org/ctgo-database-mskvorcova/internal/usecase/repository/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestUseCase(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	ctx := context.Background()

	t.Run("book operations", func(t *testing.T) {
		t.Parallel()

		expectedTime := timestamppb.New(time.Time{})
		libBook := &library.Book{
			Id:        "book-id",
			Name:      "book",
			AuthorIds: []string{"author-id"},
			CreatedAt: expectedTime,
			UpdatedAt: expectedTime,
		}

		book := entity.Book{
			ID:        "book-id",
			Name:      "book",
			AuthorIDs: []string{"author-id"},
			CreatedAt: expectedTime.AsTime(),
			UpdatedAt: expectedTime.AsTime(),
		}

		t.Run("create book", func(t *testing.T) {
			t.Parallel()

			t.Run("success", func(t *testing.T) {
				t.Parallel()
				useCase, _, mockBookRepo, outboxRepoMock, mockTransactor := createUseCase(ctrl)

				mockBookRepo.EXPECT().CreateBook(gomock.Any(), gomock.Any()).Return(book, nil)

				mockTransactor.EXPECT().
					WithTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
						return f(ctx)
					})

				outboxRepoMock.EXPECT().
					SendMessage(gomock.Any(), gomock.Any(), repository.OutboxKindBook, gomock.Any()).
					Return(nil)

				resp, err := useCase.RegisterBook(ctx, "book", []string{"author-id"})

				require.NoError(t, err)
				assert.Equal(t, &library.AddBookResponse{Book: libBook}, resp)
			})

			t.Run("author doesn't exist", func(t *testing.T) {
				t.Parallel()
				useCase, _, mockBookRepo, _, mockTransactor := createUseCase(ctrl)
				mockBookRepo.EXPECT().CreateBook(gomock.Any(), gomock.Any()).Return(entity.Book{}, entity.ErrAuthorNotFound)

				mockTransactor.EXPECT().
					WithTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
						return f(ctx)
					})

				_, err := useCase.RegisterBook(ctx, "book", []string{"doesn't exist"})

				require.Error(t, err)
				assert.ErrorIs(t, err, entity.ErrAuthorNotFound)
			})

			t.Run("duplicate", func(t *testing.T) {
				t.Parallel()
				useCase, _, mockBookRepo, _, mockTransactor := createUseCase(ctrl)
				mockBookRepo.EXPECT().CreateBook(gomock.Any(), gomock.Any()).Return(entity.Book{}, entity.ErrBookAlreadyExists)

				mockTransactor.EXPECT().
					WithTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
						return f(ctx)
					})

				_, err := useCase.RegisterBook(ctx, "book", []string{"author-id"})

				require.Error(t, err)
				assert.ErrorIs(t, err, entity.ErrBookAlreadyExists)
			})
		})

		t.Run("get book", func(t *testing.T) {
			t.Parallel()

			t.Run("success", func(t *testing.T) {
				t.Parallel()
				useCase, _, mockBookRepo, _, _ := createUseCase(ctrl)
				mockBookRepo.EXPECT().GetBook(gomock.Any(), "book-id").Return(book, nil)

				resp, err := useCase.GetBook(ctx, "book-id")

				require.NoError(t, err)
				assert.Equal(t, &library.GetBookInfoResponse{Book: libBook}, resp)
			})

			t.Run("not found", func(t *testing.T) {
				t.Parallel()
				useCase, _, mockBookRepo, _, _ := createUseCase(ctrl)
				mockBookRepo.EXPECT().GetBook(gomock.Any(), "book-id").Return(entity.Book{}, entity.ErrBookNotFound)

				_, err := useCase.GetBook(ctx, "book-id")

				assert.ErrorIs(t, err, entity.ErrBookNotFound)
			})
		})
		t.Run("update book", func(t *testing.T) {
			t.Parallel()

			t.Run("success", func(t *testing.T) {
				t.Parallel()
				useCase, _, mockBookRepo, outboxRepoMock, mockTransactor := createUseCase(ctrl)
				mockBookRepo.EXPECT().UpdateBook(gomock.Any(), "book-id", "new name", []string{"author-id"}).Return(nil)

				mockTransactor.EXPECT().
					WithTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
						return f(ctx)
					})

				outboxRepoMock.EXPECT().
					SendMessage(gomock.Any(), gomock.Any(), repository.OutboxKindBook, gomock.Any()).
					Return(nil)

				err := useCase.UpdateBook(ctx, "book-id", "new name", []string{"author-id"})
				require.NoError(t, err)
			})

			t.Run("not found", func(t *testing.T) {
				t.Parallel()
				useCase, _, mockBookRepo, _, mockTransactor := createUseCase(ctrl)
				mockBookRepo.EXPECT().UpdateBook(gomock.Any(), "book-id", "new name", []string{"author-id"}).Return(entity.ErrBookNotFound)
				mockTransactor.EXPECT().
					WithTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
						return f(ctx)
					})
				err := useCase.UpdateBook(ctx, "book-id", "new name", []string{"author-id"})
				assert.ErrorIs(t, err, entity.ErrBookNotFound)
			})

			t.Run("new author doesn't exist", func(t *testing.T) {
				t.Parallel()
				useCase, _, mockBookRepo, _, mockTransactor := createUseCase(ctrl)
				mockBookRepo.EXPECT().UpdateBook(gomock.Any(), "book-id", "new name", []string{"doesn't exist"}).Return(entity.ErrAuthorNotFound)
				mockTransactor.EXPECT().
					WithTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
						return f(ctx)
					})
				err := useCase.UpdateBook(ctx, "book-id", "new name", []string{"doesn't exist"})
				assert.ErrorIs(t, err, entity.ErrAuthorNotFound)
			})
		})

		t.Run("get books by author", func(t *testing.T) {
			t.Parallel()

			t.Run("success", func(t *testing.T) {
				t.Parallel()
				useCase, _, mockBookRepo, _, _ := createUseCase(ctrl)
				books := []entity.Book{
					{ID: "1", Name: "book1", AuthorIDs: []string{"author-id"}},
					{ID: "2", Name: "book2", AuthorIDs: []string{"author-id"}},
				}

				mockBookRepo.EXPECT().GetBooksByAuthor(ctx, "author-id").Return(books, nil)

				result, err := useCase.GetBooksByAuthor(ctx, "author-id")
				require.NoError(t, err)
				assert.Equal(t, books, result)
			})

			t.Run("author doesn't exist", func(t *testing.T) {
				t.Parallel()
				useCase, _, mockBookRepo, _, _ := createUseCase(ctrl)
				mockBookRepo.EXPECT().GetBooksByAuthor(ctx, "doesn't exist").Return(nil, entity.ErrAuthorNotFound)

				_, err := useCase.GetBooksByAuthor(ctx, "doesn't exist")
				assert.ErrorIs(t, err, entity.ErrAuthorNotFound)
			})

			t.Run("no books by author", func(t *testing.T) {
				t.Parallel()
				useCase, _, mockBookRepo, _, _ := createUseCase(ctrl)
				mockBookRepo.EXPECT().GetBooksByAuthor(ctx, "author-id").Return(nil, entity.ErrBookNotFound)

				_, err := useCase.GetBooksByAuthor(ctx, "author-id")
				assert.ErrorIs(t, err, entity.ErrBookNotFound)
			})
		})
	})

	t.Run("author operations", func(t *testing.T) {
		t.Parallel()

		author := entity.Author{ID: "author-id", Name: "name"}

		t.Run("create", func(t *testing.T) {
			t.Parallel()

			t.Run("success", func(t *testing.T) {
				t.Parallel()
				useCase, mockAuthorRepo, _, outboxRepoMock, mockTransactor := createUseCase(ctrl)
				mockAuthorRepo.EXPECT().CreateAuthor(gomock.Any(), gomock.Any()).Return(author, nil)

				mockTransactor.EXPECT().
					WithTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
						return f(ctx)
					})

				outboxRepoMock.EXPECT().
					SendMessage(gomock.Any(), gomock.Any(), repository.OutboxKindAuthor, gomock.Any()).
					Return(nil)

				resp, err := useCase.RegisterAuthor(ctx, "name")
				require.NoError(t, err)
				assert.Equal(t, &library.RegisterAuthorResponse{
					Id: author.ID,
				}, resp)
			})

			t.Run("alreadyExists", func(t *testing.T) {
				t.Parallel()
				useCase, mockAuthorRepo, _, _, mockTransactor := createUseCase(ctrl)
				mockAuthorRepo.EXPECT().CreateAuthor(gomock.Any(), gomock.Any()).Return(entity.Author{}, entity.ErrAuthorAlreadyExists)

				mockTransactor.EXPECT().
					WithTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
						return f(ctx)
					})
				_, err := useCase.RegisterAuthor(ctx, "name")
				assert.ErrorIs(t, err, entity.ErrAuthorAlreadyExists)
			})
		})

		t.Run("get author", func(t *testing.T) {
			t.Parallel()

			t.Run("success", func(t *testing.T) {
				t.Parallel()
				useCase, mockAuthorRepo, _, _, _ := createUseCase(ctrl)
				mockAuthorRepo.EXPECT().GetAuthor(gomock.Any(), "author-id").Return(author, nil)

				resp, err := useCase.GetAuthor(ctx, "author-id")
				require.NoError(t, err)
				assert.Equal(t, &library.GetAuthorInfoResponse{
					Id:   author.ID,
					Name: author.Name,
				}, resp)
			})

			t.Run("not found", func(t *testing.T) {
				t.Parallel()
				useCase, mockAuthorRepo, _, _, _ := createUseCase(ctrl)
				mockAuthorRepo.EXPECT().GetAuthor(gomock.Any(), "author-id").Return(entity.Author{}, entity.ErrAuthorNotFound)

				_, err := useCase.GetAuthor(ctx, "author-id")
				assert.ErrorIs(t, err, entity.ErrAuthorNotFound)
			})
		})
	})
}

func createUseCase(ctrl *gomock.Controller) (*libraryImpl, *mocks.MockAuthorRepository, *mocks.MockBooksRepository, *mocks.MockOutboxRepository, *mocks.MockTransactor) {
	mockBookRepo := mocks.NewMockBooksRepository(ctrl)
	mockAuthorRepo := mocks.NewMockAuthorRepository(ctrl)
	mockOutbox := mocks.NewMockOutboxRepository(ctrl)
	mockTransactor := mocks.NewMockTransactor(ctrl)

	logger := zap.NewNop()

	return New(logger, mockAuthorRepo, mockBookRepo, mockOutbox, mockTransactor), mockAuthorRepo, mockBookRepo, mockOutbox, mockTransactor
}
