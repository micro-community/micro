package client

import (
	"context"
	"time"

	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/internal/util/backoff"
)

type BackoffFunc func(ctx context.Context, req Request, attempts int) (time.Duration, error)

func exponentialBackoff(ctx context.Context, req Request, attempts int) (time.Duration, error) {
	return backoff.Do(attempts), nil
}
