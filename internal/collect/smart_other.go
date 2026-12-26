//go:build !linux

package collect

import (
	"context"
	"errors"
)

func ServeSmart(context.Context) error {
	return errors.New("the disk health helper exists only for Linux")
}

// ServeGPU is the Linux graphics helper.
func ServeGPU(context.Context) error { return errors.New("this helper is for Linux only") }
