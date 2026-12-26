//go:build !windows

package main

import (
	"context"
	"errors"
)

func serve(ctx context.Context, config, dir string) error { return start(ctx, config, dir) }

func serveSensors(context.Context, bool) error {
	return errors.New("the sensor helper is for Windows; Linux reads these sensors itself")
}
