// sentinel-server is the central server: database, API and web console.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"sentinel/internal/model"
	"sentinel/internal/server"
)

func main() {
	config := flag.String("config", "sentinel-server.json", "configuration file")
	version := flag.Bool("version", false, "print the version")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: sentinel-server [-config file] [reset-admin]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *version {
		fmt.Println(model.Version)
		return
	}
	if err := run(*config, flag.Arg(0)); err != nil {
		slog.Error("stopped", "error", err)
		os.Exit(1)
	}
}

func run(path, cmd string) error {
	cfg, err := server.LoadConfig(path)
	if err != nil {
		return err
	}
	switch cmd {
	case "":
	case "reset-admin":
		if err := server.ResetAdmin(cfg.DataDir); err != nil {
			return err
		}
		fmt.Println("The administrator was removed. Restart the server and use the new setup code.")
		return nil
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	s, err := server.New(cfg)
	if err != nil {
		return err
	}
	return s.Run(ctx)
}
