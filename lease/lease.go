package lease

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Lease is a claimed machine ID that is renewed in the background every ttl/3.
// It is safe for concurrent use.
type Lease struct {
	store Store
	id    uint16
	key   string
	owner string
	ttl   time.Duration
	now   func() time.Time

	mu       sync.Mutex
	lastOK   time.Time
	lost     bool
	released bool

	stop     chan struct{}
	done     chan struct{}
	stopOnce sync.Once
}

func newLease(store Store, id uint16, key, owner string, ttl time.Duration, now func() time.Time) *Lease {
	if now == nil {
		now = time.Now
	}
	l := &Lease{
		store: store, id: id, key: key, owner: owner, ttl: ttl, now: now,
		lastOK: now(),
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
	}
	// The renew loop lives until Release; it is intentionally not tied to the caller's ctx.
	go l.renewLoop() //nolint:contextcheck // lifetime is controlled by l.stop, not a request context
	return l
}

// ID returns the machine ID this lease holds.
func (l *Lease) ID() uint16 { return l.id }

// Err reports whether the lease can still be trusted. It returns nil while the
// lease is renewed, and an error wrapping ErrLeaseLost once the key was taken
// over or expired, the lease was released, or renewal has failed for two
// consecutive intervals (2/3 of the TTL), which is before the key can expire.
func (l *Lease) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch {
	case l.released:
		return fmt.Errorf("%w: released", ErrLeaseLost)
	case l.lost:
		return fmt.Errorf("%w: key %s is no longer owned by this process", ErrLeaseLost, l.key)
	case l.now().Sub(l.lastOK) >= l.ttl*2/3:
		return fmt.Errorf("%w: not renewed for %s", ErrLeaseLost, l.now().Sub(l.lastOK).Round(time.Millisecond))
	}
	return nil
}

// Release stops renewal and deletes the lease key if this process still owns
// it. It is safe to call more than once.
func (l *Lease) Release() {
	l.stopOnce.Do(func() {
		close(l.stop)
		<-l.done
		l.mu.Lock()
		l.released = true
		lost := l.lost
		l.mu.Unlock()
		if lost {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), l.interval())
		defer cancel()
		_, _ = l.store.CompareAndDelete(ctx, l.key, l.owner)
	})
}

func (l *Lease) interval() time.Duration {
	d := l.ttl / 3
	if d < time.Millisecond {
		d = time.Millisecond
	}
	return d
}

func (l *Lease) renewLoop() {
	defer close(l.done)
	t := time.NewTicker(l.interval())
	defer t.Stop()
	for {
		select {
		case <-l.stop:
			return
		case <-t.C:
		}
		ctx, cancel := context.WithTimeout(context.Background(), l.interval())
		ok, err := l.store.CompareAndExpire(ctx, l.key, l.owner, l.ttl)
		cancel()
		l.mu.Lock()
		switch {
		case err != nil:
			// Store trouble: keep the old lastOK; Err flips after 2/3 TTL.
		case !ok:
			// The key expired or someone else owns it: permanently lost.
			l.lost = true
			l.mu.Unlock()
			return
		default:
			l.lastOK = l.now()
		}
		l.mu.Unlock()
	}
}
