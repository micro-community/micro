package client

import (
	"context"
	"time"

	"github.com/micro-community/micro/v3/internal/upstream/gmicro/internal/util/backoff"
)

type BackoffFunc func(ctx context.Context, req Request, attempts int) (time.Duration, error)

func exponentialBackoff(ctx context.Context, req Request, attempts int) (time.Duration, error) {
	return backoff.Do(attempts), nil
}
