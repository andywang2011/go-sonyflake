package lease

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

type memStore struct {
	mu   sync.Mutex
	data map[string]string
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

func (m *memStore) Del(_ context.Context, key string) error {
	m.mu.Lock()
	delete(m.data, key)
	m.mu.Unlock()
	return nil
}

func TestNewAllocator_Validation(t *testing.T) {
	if _, err := NewAllocator(nil, "", time.Second); err == nil {
		t.Fatal("expected nil store error")
	}
	if _, err := NewAllocator(newMemStore(), "", 0); err == nil {
		t.Fatal("expected ttl error")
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
	if len(store.data) != 0 {
		t.Fatalf("expected empty store, got %v", store.data)
	}
}

func TestAllocate_Exhausted(t *testing.T) {
	deny := &denyStore{}
	a, err := NewAllocatorForTest(deny, "m:", time.Second, "x", func() uint16 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = a.Allocate(context.Background())
	if err == nil {
		t.Fatal("expected exhausted error")
	}
}

type denyStore struct{}

func (denyStore) SetNX(context.Context, string, string, time.Duration) (bool, error) {
	return false, nil
}
func (denyStore) Del(context.Context, string) error { return nil }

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
func (e *errStore) Del(context.Context, string) error { return nil }
