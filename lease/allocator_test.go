package lease

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// memStore is an in-memory Store. expire simulates a TTL expiry.
type memStore struct {
	mu          sync.Mutex
	data        map[string]string
	expireCalls int
	deleteCalls int
	expireErr   error
}

func newMemStore() *memStore {
	return &memStore{data: make(map[string]string)}
}

func (m *memStore) SetNX(_ context.Context, key string, val string, _ time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.data[key]; ok {
		return false, nil
	}
	m.data[key] = val
	return true, nil
}

func (m *memStore) CompareAndExpire(_ context.Context, key, val string, _ time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.expireCalls++
	if m.expireErr != nil {
		return false, m.expireErr
	}
	return m.data[key] == val, nil
}

func (m *memStore) CompareAndDelete(_ context.Context, key, val string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deleteCalls++
	if m.data[key] != val {
		return false, nil
	}
	delete(m.data, key)
	return true, nil
}

func (m *memStore) expire(key string) {
	m.mu.Lock()
	delete(m.data, key)
	m.mu.Unlock()
}

func (m *memStore) owner(key string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.data[key]
}

func (m *memStore) calls() (expire, del int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.expireCalls, m.deleteCalls
}

func (m *memStore) setExpireErr(err error) {
	m.mu.Lock()
	m.expireErr = err
	m.mu.Unlock()
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestNewAllocator_Validation(t *testing.T) {
	if _, err := NewAllocator(nil, "", time.Second); err == nil {
		t.Fatal("expected nil store error")
	}
	if _, err := NewAllocator(newMemStore(), "", 0); err == nil {
		t.Fatal("expected ttl error")
	}
}

func TestNewAllocator_DefaultPrefix(t *testing.T) {
	store := newMemStore()
	a, err := NewAllocator(store, "", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	l, err := a.AllocateLease(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()
	found := false
	store.mu.Lock()
	for k := range store.data {
		found = found || strings.HasPrefix(k, "sonyflake:machine:")
	}
	store.mu.Unlock()
	if !found {
		t.Fatalf("default prefix not used: %v", store.data)
	}
}

func TestAllocate_AndRelease(t *testing.T) {
	store := newMemStore()
	a, err := NewAllocatorForTest(store, "m:", time.Second, "inst-1", func() uint16 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	id, release, err := a.Allocate(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if id != 1 {
		t.Fatalf("id=%d", id)
	}
	if len(store.data) != 1 {
		t.Fatalf("store=%v", store.data)
	}
	// Second allocator starting at 1 should get 2.
	b, _ := NewAllocatorForTest(store, "m:", time.Second, "inst-2", func() uint16 { return 1 })
	id2, release2, err := b.Allocate(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if id2 != 2 {
		t.Fatalf("id2=%d", id2)
	}
	release()
	release2()
	release() // idempotent
	if len(store.data) != 0 {
		t.Fatalf("expected empty store, got %v", store.data)
	}
}

func TestAllocate_Exhausted(t *testing.T) {
	a, err := NewAllocatorForTest(denyStore{}, "m:", time.Second, "x", func() uint16 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = a.Allocate(context.Background()); err == nil {
		t.Fatal("expected exhausted error")
	}
	if _, err = a.AllocateLease(context.Background()); err == nil {
		t.Fatal("expected exhausted error from AllocateLease")
	}
}

type denyStore struct{}

func (denyStore) SetNX(context.Context, string, string, time.Duration) (bool, error) {
	return false, nil
}
func (denyStore) CompareAndExpire(context.Context, string, string, time.Duration) (bool, error) {
	return false, nil
}
func (denyStore) CompareAndDelete(context.Context, string, string) (bool, error) { return false, nil }

func TestAllocate_SetNXError(t *testing.T) {
	store := &errStore{err: errors.New("boom")}
	a, _ := NewAllocatorForTest(store, "m:", time.Second, "x", func() uint16 { return 7 })
	_, _, err := a.Allocate(context.Background())
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err=%v", err)
	}
}

type errStore struct{ err error }

func (e *errStore) SetNX(context.Context, string, string, time.Duration) (bool, error) {
	return false, e.err
}
func (e *errStore) CompareAndExpire(context.Context, string, string, time.Duration) (bool, error) {
	return false, e.err
}
func (e *errStore) CompareAndDelete(context.Context, string, string) (bool, error) {
	return false, e.err
}

func TestAllocator_NotConfigured(t *testing.T) {
	var a *allocator
	if _, err := a.AllocateLease(context.Background()); err == nil {
		t.Fatal("nil allocator must error")
	}
	if _, _, err := (&allocator{}).Allocate(context.Background()); err == nil {
		t.Fatal("allocator without store must error")
	}
}

func TestNewAllocatorForTest_PropagatesValidation(t *testing.T) {
	if _, err := NewAllocatorForTest(nil, "", time.Second, "", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestRandomMachineStart_InRange(t *testing.T) {
	for i := 0; i < 50; i++ {
		if n := randomMachineStart(); n < 1 {
			t.Fatalf("start=%d", n)
		}
	}
}

// S-107: a stale release must not delete the new owner's lease.
func TestRelease_DoesNotDeleteNewOwnersLease(t *testing.T) {
	store := newMemStore()
	a, _ := NewAllocatorForTest(store, "m:", time.Hour, "inst-A", func() uint16 { return 7 })
	idA, releaseA, err := a.Allocate(context.Background())
	if err != nil || idA != 7 {
		t.Fatalf("A: id=%d err=%v", idA, err)
	}
	store.expire("m:7") // TTL expiry
	b, _ := NewAllocatorForTest(store, "m:", time.Hour, "inst-B", func() uint16 { return 7 })
	idB, releaseB, err := b.Allocate(context.Background())
	if err != nil || idB != 7 {
		t.Fatalf("B: id=%d err=%v", idB, err)
	}
	releaseA()
	if got := store.owner("m:7"); got != "inst-B" {
		t.Fatalf("A's release removed B's lease: owner=%q", got)
	}
	releaseB()
	if got := store.owner("m:7"); got != "" {
		t.Fatalf("B's release must delete its own lease, owner=%q", got)
	}
}

// S-107: the lease is renewed in the background and stays healthy.
func TestLease_RenewsInBackground(t *testing.T) {
	store := newMemStore()
	a, _ := NewAllocatorForTest(store, "m:", 30*time.Millisecond, "inst-A", func() uint16 { return 3 })
	l, err := a.AllocateLease(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()
	if l.ID() != 3 {
		t.Fatalf("id=%d", l.ID())
	}
	eventually(t, "three renewals", func() bool { e, _ := store.calls(); return e >= 3 })
	if err := l.Err(); err != nil {
		t.Fatalf("renewed lease reported %v", err)
	}
}

// S-107: when the key expired and was taken over, the lease reports it lost.
func TestLease_LostWhenTakenOver(t *testing.T) {
	store := newMemStore()
	a, _ := NewAllocatorForTest(store, "m:", 30*time.Millisecond, "inst-A", func() uint16 { return 9 })
	l, err := a.AllocateLease(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	store.expire("m:9")
	if _, err := store.SetNX(context.Background(), "m:9", "inst-B", time.Hour); err != nil {
		t.Fatal(err)
	}
	eventually(t, "lease reported lost", func() bool { return l.Err() != nil })
	if err := l.Err(); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("err=%v, want ErrLeaseLost", err)
	}
	// Releasing a lost lease must not touch the new owner's key.
	l.Release()
	if _, del := store.calls(); del != 0 {
		t.Fatalf("lost lease issued %d deletes", del)
	}
	if got := store.owner("m:9"); got != "inst-B" {
		t.Fatalf("owner=%q", got)
	}
}

// S-107: if the store keeps failing, the lease becomes unhealthy before the key can expire.
func TestLease_UnhealthyWhenRenewalKeepsFailing(t *testing.T) {
	store := newMemStore()
	store.setExpireErr(errors.New("redis down"))
	a, _ := NewAllocatorForTest(store, "m:", 30*time.Millisecond, "inst-A", func() uint16 { return 4 })
	l, err := a.AllocateLease(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()
	eventually(t, "lease unhealthy", func() bool { return l.Err() != nil })
	if !errors.Is(l.Err(), ErrLeaseLost) {
		t.Fatalf("err=%v", l.Err())
	}
	// Redis comes back and the key is still ours: the lease recovers.
	store.setExpireErr(nil)
	eventually(t, "lease healthy again", func() bool { return l.Err() == nil })
}

func TestLease_ErrTimeBranches(t *testing.T) {
	store := newMemStore()
	now := time.Unix(1_000_000, 0)
	var mu sync.Mutex
	clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	advance := func(d time.Duration) { mu.Lock(); now = now.Add(d); mu.Unlock() }

	// Hour TTL: the renew ticker never fires during the test.
	a, _ := NewAllocatorForTest(store, "m:", time.Hour, "inst-A", func() uint16 { return 1 })
	a.(*allocator).now = clock
	l, err := a.AllocateLease(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()
	if err := l.Err(); err != nil {
		t.Fatalf("fresh lease: %v", err)
	}
	advance(39 * time.Minute) // < 2/3 TTL
	if err := l.Err(); err != nil {
		t.Fatalf("within margin: %v", err)
	}
	advance(2 * time.Minute) // > 2/3 TTL
	if err := l.Err(); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("past margin: %v", err)
	}
}

func TestLease_ReleaseStopsRenewalAndMarksLost(t *testing.T) {
	store := newMemStore()
	a, _ := NewAllocatorForTest(store, "m:", 30*time.Millisecond, "inst-A", func() uint16 { return 6 })
	l, _ := a.AllocateLease(context.Background())
	eventually(t, "a renewal", func() bool { e, _ := store.calls(); return e >= 1 })
	l.Release()
	if !errors.Is(l.Err(), ErrLeaseLost) {
		t.Fatalf("released lease must report ErrLeaseLost, got %v", l.Err())
	}
	before, _ := store.calls()
	time.Sleep(100 * time.Millisecond)
	if after, _ := store.calls(); after != before {
		t.Fatalf("renewal continued after release: %d -> %d", before, after)
	}
	if got := store.owner("m:6"); got != "" {
		t.Fatalf("key not deleted on release: %q", got)
	}
}

func TestLease_TinyTTLStillRuns(t *testing.T) {
	store := newMemStore()
	a, _ := NewAllocatorForTest(store, "m:", time.Microsecond, "inst-A", func() uint16 { return 2 })
	l, err := a.AllocateLease(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if l.interval() != time.Millisecond {
		t.Fatalf("interval=%v", l.interval())
	}
	l.Release()
}

func TestStoreScripts_Contract(t *testing.T) {
	for _, want := range []string{"GET", "ARGV[1]", "PEXPIRE"} {
		if !strings.Contains(CompareAndExpireScript, want) {
			t.Errorf("CompareAndExpireScript missing %q", want)
		}
	}
	for _, want := range []string{"GET", "ARGV[1]", "DEL"} {
		if !strings.Contains(CompareAndDeleteScript, want) {
			t.Errorf("CompareAndDeleteScript missing %q", want)
		}
	}
}
