package lease

import (
	"context"
	"time"
)

// Store is the Redis-like subset used for machine-ID leases.
type Store interface {
	// SetNX sets key to val with ttl only if the key does not exist.
	SetNX(ctx context.Context, key string, val string, ttl time.Duration) (bool, error)
	// Del deletes key.
	Del(ctx context.Context, key string) error
}
