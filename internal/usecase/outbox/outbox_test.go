package outbox

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/itmo-org/ctgo-database-mskvorcova/config"
	"github.com/itmo-org/ctgo-database-mskvorcova/internal/usecase/repository"
	"github.com/itmo-org/ctgo-database-mskvorcova/internal/usecase/repository/mocks"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func createOutboxDependencies(t *testing.T) (*outboxImpl, *mocks.MockOutboxRepository, *mocks.MockTransactor, *gomock.Controller) {
	t.Helper()

	ctrl := gomock.NewController(t)

	logger, _ := zap.NewDevelopment()
	cfg, _ := config.New()
	cfg.Outbox.Enabled = true

	mockOutbox := mocks.NewMockOutboxRepository(ctrl)
	mockTransactor := mocks.NewMockTransactor(ctrl)

	globalHandler := func(kind repository.OutboxKind) (KindHandler, error) {
		return func(ctx context.Context, data []byte) error {
			return nil
		}, nil
	}

	outbox := New(logger, mockOutbox, globalHandler, cfg, mockTransactor)
	return outbox, mockOutbox, mockTransactor, ctrl
}

func tempEnv(envs map[string]string) func() {
	originals := make(map[string]string)

	for key, value := range envs {
		originals[key] = os.Getenv(key)
		err := os.Setenv(key, value)
		if err != nil {
			return nil
		}
	}

	return func() {
		for key, value := range originals {
			if value == "" {
				err := os.Unsetenv(key)
				if err != nil {
					return
				}
			} else {
				err := os.Setenv(key, value)
				if err != nil {
					return
				}
			}
		}
	}
}

func TestOutbox(t *testing.T) {
	t.Parallel()

	defaultEnv := map[string]string{
		"GRPC_PORT":                 "50051",
		"GRPC_GATEWAY_PORT":         "8080",
		"POSTGRES_HOST":             "localhost",
		"POSTGRES_PORT":             "5432",
		"POSTGRES_DB":               "testdb",
		"POSTGRES_USER":             "testuser",
		"POSTGRES_PASSWORD":         "testpassword",
		"OUTBOX_ENABLED":            "true",
		"OUTBOX_WORKERS":            "3",
		"OUTBOX_BATCH_SIZE":         "100",
		"OUTBOX_WAIT_TIME_MS":       "500",
		"OUTBOX_IN_PROGRESS_TTL_MS": "10000",
		"OUTBOX_AUTHOR_SEND_URL":    "http://example.com/author",
		"OUTBOX_BOOK_SEND_URL":      "http://example.com/book",
	}

	t.Run("Success", func(t *testing.T) {
		t.Parallel()
		restore := tempEnv(defaultEnv)
		defer restore()

		ctx := context.Background()
		outbox, mockOutbox, mockTransactor, ctrl := createOutboxDependencies(t)
		defer ctrl.Finish()

		messages := []repository.OutboxData{
			{
				IdempotencyKey: "key1",
				Kind:           repository.OutboxKindBook,
				RawData:        []byte("test data"),
			},
		}

		mockTransactor.EXPECT().
			WithTx(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
				return f(ctx)
			}).AnyTimes()

		mockOutbox.EXPECT().
			GetMessages(ctx, 10, time.Minute).
			Return(messages, nil).AnyTimes()

		mockOutbox.EXPECT().
			MarkAsProcessed(ctx, []string{"key1"}).
			Return(nil).AnyTimes()

		outbox.Start(ctx, 1, 10, time.Millisecond, time.Minute)
		time.Sleep(50 * time.Millisecond)
	})

	t.Run("SendMessageSuccess", func(t *testing.T) {
		t.Parallel()
		restore := tempEnv(defaultEnv)
		defer restore()

		ctx := context.Background()
		outbox, mockOutbox, _, ctrl := createOutboxDependencies(t)
		defer ctrl.Finish()

		mockOutbox.EXPECT().
			SendMessage(ctx, "key1", repository.OutboxKindBook, []byte("data")).
			Return(nil)

		err := outbox.outboxRepository.SendMessage(ctx, "key1", repository.OutboxKindBook, []byte("data"))
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("SendMessageError", func(t *testing.T) {
		t.Parallel()
		restore := tempEnv(defaultEnv)
		defer restore()

		ctx := context.Background()
		outbox, mockOutbox, _, ctrl := createOutboxDependencies(t)
		defer ctrl.Finish()

		mockOutbox.EXPECT().
			SendMessage(ctx, "key1", repository.OutboxKindBook, []byte("data")).
			Return(errors.New("send error"))

		err := outbox.outboxRepository.SendMessage(ctx, "key1", repository.OutboxKindBook, []byte("data"))
		if err == nil {
			t.Error("expected error, got nil")
		}
	})
}
