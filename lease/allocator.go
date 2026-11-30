package lease

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"os"
	"sync"
	"time"
)

// MaxMachineID is the upper bound for allocatable machine IDs.
const MaxMachineID = 65535

// Allocator claims a process-scoped machine ID via Store.SetNX.
type Allocator interface {
	// Allocate claims the first free id in 1..65535 from a random start.
	// release deletes the lease key; it is safe to call once.
	Allocate(ctx context.Context) (id uint16, release func(), err error)
}

type allocator struct {
	store     Store
	keyPrefix string
	ttl       time.Duration
	instance  string
	randStart func() uint16
}

// NewAllocator builds an Allocator. keyPrefix is formatted as prefix+id
// (default "sonyflake:machine:" → "sonyflake:machine:42"). ttl must be > 0.
func NewAllocator(store Store, keyPrefix string, ttl time.Duration) (Allocator, error) {
	if store == nil {
		return nil, fmt.Errorf("lease: nil store")
	}
	if ttl <= 0 {
		return nil, fmt.Errorf("lease: ttl must be positive")
	}
	if keyPrefix == "" {
		keyPrefix = "sonyflake:machine:"
	}
	host, _ := os.Hostname()
	inst := fmt.Sprintf("%s:%d:%d", host, os.Getpid(), time.Now().UnixNano())
	return &allocator{
		store:     store,
		keyPrefix: keyPrefix,
		ttl:       ttl,
		instance:  inst,
		randStart: randomMachineStart,
	}, nil
}

// NewAllocatorForTest exposes injectable instance and randStart for unit tests.
func NewAllocatorForTest(store Store, keyPrefix string, ttl time.Duration, instance string, randStart func() uint16) (Allocator, error) {
	a, err := NewAllocator(store, keyPrefix, ttl)
	if err != nil {
		return nil, err
	}
	impl := a.(*allocator)
	if instance != "" {
		impl.instance = instance
	}
	if randStart != nil {
		impl.randStart = randStart
	}
	return impl, nil
}

func randomMachineStart() uint16 {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 1
	}
	n := binary.BigEndian.Uint16(b[:])
	if n == 0 {
		return 1
	}
	return n
}

func (a *allocator) Allocate(ctx context.Context) (uint16, func(), error) {
	if a == nil || a.store == nil {
		return 0, nil, fmt.Errorf("lease: allocator not configured")
	}
	start := a.randStart()
	if start < 1 {
		start = 1
	}
	for i := 0; i < MaxMachineID; i++ {
		id := uint16((int(start)-1+i)%MaxMachineID + 1)
		key := fmt.Sprintf("%s%d", a.keyPrefix, id)
		ok, err := a.store.SetNX(ctx, key, a.instance, a.ttl)
		if err != nil {
			return 0, nil, fmt.Errorf("lease: SetNX %d: %w", id, err)
		}
		if !ok {
			continue
		}
		var once sync.Once
		release := func() {
			once.Do(func() {
				_ = a.store.Del(context.Background(), key)
			})
		}
		return id, release, nil
	}
	return 0, nil, fmt.Errorf("lease: no free id in 1..%d", MaxMachineID)
}
