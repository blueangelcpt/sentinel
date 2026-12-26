package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/svc"

	"sentinel/internal/collect"
)

type service struct {
	run func(context.Context) error
	// at once: the work cannot be interrupted, and leaves nothing half done
	abrupt bool
}

// Execute answers the Windows service manager while the agent runs.
func (s service) Execute(_ []string, req <-chan svc.ChangeRequest, st chan<- svc.Status) (bool, uint32) {
	st <- svc.Status{State: svc.StartPending}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.run(ctx) }()
	st <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for {
		select {
		case err := <-done:
			if err != nil {
				slog.Error("stopped", "error", err)
				return true, 1 // the service manager restarts it
			}
			return false, 0
		case c := <-req:
			switch c.Cmd {
			case svc.Interrogate:
				st <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				st <- svc.Status{State: svc.StopPending, WaitHint: 8000}
				cancel()
				if !s.abrupt {
					<-done
				}
				return false, 0
			}
		}
	}
}

func serve(ctx context.Context, config, dir string) error {
	is, err := svc.IsWindowsService()
	if err != nil || !is {
		return start(ctx, config, dir)
	}
	// A service has no console. Keep one log, and one before it.
	p := filepath.Join(dir, "agent.log")
	if fi, err := os.Stat(p); err == nil && fi.Size() > 1<<20 {
		os.Remove(p + ".old")
		os.Rename(p, p+".old")
	}
	if f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		defer f.Close()
		slog.SetDefault(slog.New(slog.NewTextHandler(f, nil)))
	}
	return svc.Run("SentinelAgent", service{run: func(ctx context.Context) error { return start(ctx, config, dir) }})
}

// serveSensors runs the sensor helper, as a service or by hand.
func serveSensors(ctx context.Context, once bool) error {
	if once {
		return collect.SensorsOnce(os.Stdout)
	}
	is, err := svc.IsWindowsService()
	if err != nil || !is {
		return collect.ServeSensors(ctx)
	}
	return svc.Run("SentinelSensors", service{run: collect.ServeSensors, abrupt: true})
}
