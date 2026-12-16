# go-sonyflake

Sonyflake ID generator with injectable machine ID and epoch. See `lease` for Redis-like machine-ID allocation.

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-sonyflake.svg)](https://pkg.go.dev/github.com/andywang2011/go-sonyflake)
[![test](https://github.com/andywang2011/go-sonyflake/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-sonyflake/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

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

Runnable examples are the `Example*` functions in `example_test.go`; they compile and run with the test suite and render on [pkg.go.dev](https://pkg.go.dev/github.com/andywang2011/go-sonyflake#pkg-examples).

## License

MIT — see [LICENSE](LICENSE).
