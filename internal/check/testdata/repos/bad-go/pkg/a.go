package pkg

import (
	"fmt"
	_ "unsafe"
)

//go:linkname now runtime.nanotime
func now() int64

var _ = fmt.Sprint
