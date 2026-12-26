//go:build !windows

package main

import "context"

func serve(ctx context.Context, config, dir string) error { return start(ctx, config, dir) }
