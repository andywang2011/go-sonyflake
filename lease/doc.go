// Package lease allocates Sonyflake machine IDs (1..65535) via a Redis-like
// SetNX/Del store.
//
// Design constraints:
//   - Callers inject Store; the library does not import a Redis client.
//   - NewAllocator returns an Allocator; Allocate claims an id and returns a
//     release function that deletes the lease key.
//   - No package-level singletons; no env or host metadata reads inside Store.
package lease
