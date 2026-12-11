// Package lease allocates Sonyflake machine IDs (1..65535) via a Redis-like
// store and keeps them alive.
//
// Design constraints:
//   - Callers inject Store; the library does not import a Redis client. The
//     compare-and-expire / compare-and-delete operations must be atomic (see
//     CompareAndExpireScript and CompareAndDeleteScript).
//   - NewAllocator returns an Allocator; AllocateLease claims an id and renews
//     it every ttl/3 in the background. Lease.Err reports when the id may belong
//     to someone else (taken over, or renewal failed for 2/3 of the TTL); pass
//     it as sonyflake.Config.Healthy so NextID fails instead of issuing
//     duplicate IDs. Release stops renewal and deletes only this owner's key.
//   - No package-level singletons; no env or host metadata reads inside Store.
package lease
