// sentinel-agent reads this computer's hardware and reports it to a Sentinel
// server. It is read-only and accepts no commands.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"sentinel/internal/agent"
	"sentinel/internal/collect"
	"sentinel/internal/model"
)

func main() {
	cmd, args := "help", []string{}
	if len(os.Args) > 1 {
		cmd, args = os.Args[1], os.Args[2:]
	}
	f := flag.NewFlagSet(cmd, flag.ExitOnError)
	dir := f.String("dir", ".", "folder for this computer's identity")
	config := f.String("config", "", "configuration file (default: sentinel-agent.json in -dir)")
	once := f.Bool("once", false, "sensors: print one reading and stop")
	f.Parse(args)
	if *config == "" {
		*config = filepath.Join(*dir, "sentinel-agent.json")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var err error
	switch cmd {
	case "run":
		err = serve(ctx, *config, *dir)
	case "smart":
		err = collect.ServeSmart(ctx)
	case "sensors":
		err = serveSensors(ctx, *once)
	case "gpu":
		err = collect.ServeGPU(ctx)
	case "check":
		agent.Check(ctx, os.Stdout)
	case "version":
		fmt.Println(model.Version)
	default:
		fmt.Println("sentinel-agent run -dir folder [-config file]   report to the server\nsentinel-agent check                            show what can be read here\nsentinel-agent smart                            disk health helper (Linux, needs root)\nsentinel-agent gpu                              Intel graphics helper (Linux, needs CAP_PERFMON)\nsentinel-agent sensors [-once]                   CPU, board and fan sensor helper (Windows, needs administrator)\nsentinel-agent version")
	}
	if err != nil {
		slog.Error("stopped", "error", err)
		os.Exit(1)
	}
}

func start(ctx context.Context, config, dir string) error {
	a, err := agent.New(config, dir)
	if err != nil {
		return err
	}
	return a.Run(ctx)
}
