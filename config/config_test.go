package config_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/itmo-org/ctgo-database-mskvorcova/config"
)

func TestNewConfig_Success(t *testing.T) {
	t.Setenv("GRPC_PORT", "50051")
	t.Setenv("GRPC_GATEWAY_PORT", "8080")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "5432")
	t.Setenv("POSTGRES_DB", "test_db")
	t.Setenv("POSTGRES_USER", "test_user")
	t.Setenv("POSTGRES_PASSWORD", "test_password")

	t.Setenv("OUTBOX_ENABLED", "true")
	t.Setenv("OUTBOX_WORKERS", "5")
	t.Setenv("OUTBOX_BATCH_SIZE", "100")
	t.Setenv("OUTBOX_WAIT_TIME_MS", "200")
	t.Setenv("OUTBOX_IN_PROGRESS_TTL_MS", "1000")
	t.Setenv("OUTBOX_AUTHOR_SEND_URL", "http://authors")
	t.Setenv("OUTBOX_BOOK_SEND_URL", "http://books")

	cfg, err := config.New()
	require.NoError(t, err)

	require.Equal(t, "50051", cfg.GRPC.Port)
	require.Equal(t, "8080", cfg.GRPC.GatewayPort)

	require.Equal(t, "localhost", cfg.PG.Host)
	require.Equal(t, "5432", cfg.PG.Port)
	t.Setenv("POSTGRES_DB", "test_db")
	t.Setenv("POSTGRES_USER", "test_user")
	t.Setenv("POSTGRES_PASSWORD", "test_password")

	require.Equal(t, "postgres://test_user:test_password@localhost:5432/test_db?sslmode=disable", cfg.PG.URL)

	require.True(t, cfg.Outbox.Enabled)
	require.Equal(t, 5, cfg.Outbox.Workers)
	require.Equal(t, 100, cfg.Outbox.BatchSize)
	require.Equal(t, 200*time.Millisecond, cfg.Outbox.WaitTimeMS)
	require.Equal(t, 1000*time.Millisecond, cfg.Outbox.InProgressTTLMS)
	require.Equal(t, "http://authors", cfg.Outbox.AuthorSendURL)
	require.Equal(t, "http://books", cfg.Outbox.BookSendURL)
}

func TestNewConfig_OutboxDisabled(t *testing.T) {
	t.Setenv("GRPC_PORT", "50051")
	t.Setenv("GRPC_GATEWAY_PORT", "8080")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "5432")
	t.Setenv("POSTGRES_DB", "test_db")
	t.Setenv("POSTGRES_USER", "test_user")
	t.Setenv("POSTGRES_PASSWORD", "test_password")

	t.Setenv("OUTBOX_ENABLED", "false")

	cfg, err := config.New()
	require.NoError(t, err)

	require.False(t, cfg.Outbox.Enabled)
}

func TestNewConfig_InvalidOutboxWorkers(t *testing.T) {
	t.Setenv("GRPC_PORT", "50051")
	t.Setenv("GRPC_GATEWAY_PORT", "8080")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "5432")
	t.Setenv("POSTGRES_DB", "test_db")
	t.Setenv("POSTGRES_USER", "test_user")
	t.Setenv("POSTGRES_PASSWORD", "test_password")

	t.Setenv("OUTBOX_ENABLED", "true")
	t.Setenv("OUTBOX_WORKERS", "invalid")

	_, err := config.New()
	require.Error(t, err)
}
