package sonyflake

import (
	"testing"
	"time"
)

func TestStartTimeInTheFutureIsRejectedByValidate(t *testing.T) {
	cfg := Config{MachineID: 1, StartTime: time.Now().Add(time.Hour)}
	if err := cfg.Validate(); err == nil {
		t.Fatal("future start time accepted")
	}
	if _, err := New(cfg); err == nil {
		t.Fatal("New accepted a future start time")
	}
	ok := Config{MachineID: 1, StartTime: time.Now().Add(-time.Hour)}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
}
