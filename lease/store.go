package lease

import (
	"context"
	"time"
)

// CompareAndExpireScript is the Lua script a Store should run for
// CompareAndExpire: KEYS[1] is the lease key, ARGV[1] the owner, ARGV[2] the new
// TTL in milliseconds. It returns 1 when the key was owned and renewed, else 0.
const CompareAndExpireScript = `if redis.call('GET', KEYS[1]) == ARGV[1] then
  return redis.call('PEXPIRE', KEYS[1], ARGV[2])
end
return 0`

// CompareAndDeleteScript is the Lua script a Store should run for
// CompareAndDelete: KEYS[1] is the lease key, ARGV[1] the owner. It returns 1
// when the key was owned and deleted, else 0.
const CompareAndDeleteScript = `if redis.call('GET', KEYS[1]) == ARGV[1] then
  return redis.call('DEL', KEYS[1])
end
return 0`

// Store is the Redis-like subset used for machine-ID leases. The two
// compare-and-* operations must be atomic (see the Lua scripts above): a plain
// GET followed by DEL/EXPIRE would let a process that lost its lease act on the
// next owner's key.
type Store interface {
	// SetNX sets key to val with ttl only if the key does not exist.
	SetNX(ctx context.Context, key string, val string, ttl time.Duration) (bool, error)
	// CompareAndExpire sets the TTL of key to ttl only if its value equals val.
	// It reports false when the key is missing or owned by someone else.
	CompareAndExpire(ctx context.Context, key string, val string, ttl time.Duration) (bool, error)
	// CompareAndDelete deletes key only if its value equals val.
	// It reports false when the key is missing or owned by someone else.
	CompareAndDelete(ctx context.Context, key string, val string) (bool, error)
}
