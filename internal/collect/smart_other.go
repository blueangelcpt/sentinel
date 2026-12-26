//go:build !linux

package collect

import (
	"context"
	"errors"
)

func ServeSmart(context.Context) error {
	return errors.New("the disk health helper exists only for Linux")
}
