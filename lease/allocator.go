package lease

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"time"
)

// MaxMachineID is the upper bound for allocatable machine IDs.
const MaxMachineID = 65535

// ErrLeaseLost is returned by Lease.Err once the machine-ID lease can no longer
// be trusted: it was taken over or expired, renewal kept failing, or it was released.
var ErrLeaseLost = errors.New("lease: machine id lease lost")

// Allocator claims a process-scoped machine ID via Store.SetNX and keeps it
// alive with periodic renewal.
type Allocator interface {
	// Allocate claims the first free id in 1..65535 from a random start and
	// starts renewing it every ttl/3. release stops renewal and deletes the
	// lease key only if this process still owns it; it is safe to call more
	// than once. Use AllocateLease to learn when the lease is lost.
	Allocate(ctx context.Context) (id uint16, release func(), err error)
	// AllocateLease is Allocate returning a Lease handle, so the caller can stop
	// generating IDs (for example with sonyflake.Config.Healthy = lease.Err) as
	// soon as the id may belong to someone else.
	AllocateLease(ctx context.Context) (*Lease, error)
}

type allocator struct {
	store     Store
	keyPrefix string
	ttl       time.Duration
	instance  string
	randStart func() uint16
	now       func() time.Time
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
		now:       time.Now,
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
	l, err := a.AllocateLease(ctx)
	if err != nil {
		return 0, nil, err
	}
	return l.ID(), l.Release, nil
}

func (a *allocator) AllocateLease(ctx context.Context) (*Lease, error) {
	if a == nil || a.store == nil {
		return nil, fmt.Errorf("lease: allocator not configured")
	}
	start := a.randStart()
	if start < 1 {
		start = 1
	}
	for i := 0; i < MaxMachineID; i++ {
		// The modulo keeps the value in 1..MaxMachineID (65535), which fits uint16.
		id := uint16((int(start)-1+i)%MaxMachineID + 1) //nolint:gosec // G115: bounded by the modulo above
		key := fmt.Sprintf("%s%d", a.keyPrefix, id)
		ok, err := a.store.SetNX(ctx, key, a.instance, a.ttl)
		if err != nil {
			return nil, fmt.Errorf("lease: SetNX %d: %w", id, err)
		}
		if !ok {
			continue
		}
		return newLease(a.store, id, key, a.instance, a.ttl, a.now), nil //nolint:contextcheck // the renew loop outlives ctx; Release stops it
	}
	return nil, fmt.Errorf("lease: no free id in 1..%d", MaxMachineID)
}
