# go-sonyflake

Sonyflake ID generator with injectable machine ID and epoch. See `lease` for Redis-like machine-ID allocation.

## Install

```bash
go get github.com/andywang2011/go-sonyflake@latest
```

## Quick start

```go
import (
	"fmt"

	"github.com/andywang2011/go-sonyflake"
)

cfg := sonyflake.DefaultConfig()
cfg.MachineID = 42

gen, err := sonyflake.New(cfg)
if err != nil {
	fmt.Println("init error")
	return
}

id, err := gen.NextID()
if err != nil {
	fmt.Println("next error")
	return
}
fmt.Println(id > 0)
```

## Examples

Runnable, compile-checked examples live in the `example_test.go` files and render on pkg.go.dev: see `ExampleGenerator_NextID` and the other `Example*` functions. Examples that need a live server are compiled but not run.

## License

MIT — see [LICENSE](LICENSE).
