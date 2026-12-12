package sonyflake_test

import (
	"fmt"

	"github.com/andywang2011/go-sonyflake"
)

// The application supplies the MachineID; the library only generates IDs.
func ExampleGenerator_NextID() {
	cfg := sonyflake.DefaultConfig()
	cfg.MachineID = 1 // in production: from env, DB, or a lease coordinator

	gen, err := sonyflake.New(cfg)
	if err != nil {
		fmt.Println("config:", err)
		return
	}
	for i := 0; i < 3; i++ {
		id, err := gen.NextID()
		if err != nil {
			fmt.Println("next id:", err)
			return
		}
		fmt.Println(id > 0)
	}
	// Output:
	// true
	// true
	// true
}
