// Package sonyflake wraps Sonyflake with injectable Config (MachineID from the application).
//
// Design constraints:
//   - MachineID and StartTime come from the caller; no env, viper, or host metadata reads.
//   - No package-level singletons; create a Generator with New and reuse it for the process lifetime.
//
// The lease subpackage allocates machine IDs via a Redis-like Store (SetNX plus
// owner-checked renew/delete) and keeps the lease alive; wire (*lease.Lease).Err
// into Config.Healthy so a process that lost its lease stops issuing IDs.
package sonyflake
