package main

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
)

func TestGetSet(t *testing.T) {
	const REDIS_IMAGE = "redis:8.6.2-alpine"
	t.Setenv("TESTCONTAINERS_RYUK_CONTAINER_PRIVILEGED", "true")
	ctx := context.Background()

	redisContainer, err := tcredis.Run(ctx, REDIS_IMAGE)
	testcontainers.CleanupContainer(t, redisContainer)
	if err != nil {
		t.Fatalf("error during build Redis: %v", err)
	}

	redisURL, err := redisContainer.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("error during connection string: %v", err)
	}

	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		t.Fatalf("error during parse url: %v", err)
	}

	client := redis.NewClient(opts)

	t.Cleanup(func() {
		_ = client.Close()
	})

	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("error during connection with Redis: %v", err)
	}

	store := NewStore(client)

	if err := store.Set(ctx, "user:1", "John Doe", time.Minute); err != nil {
		t.Fatalf("erro IN SET: %v", err)
	}

	got, err := store.Get(ctx, "user:1")
	if err != nil {
		t.Fatalf("erro IN GET: %v", err)
	}

	if got != "John Doe" {
		t.Fatalf("expected=%q, got=%q", got, "John Doe")
	}
	t.Logf("Expected result reached: %s", got)
}
