package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"sync"

	"github.com/ericx-x/oculus/internal/config"
	"github.com/ericx-x/oculus/internal/daemon"
	"github.com/ericx-x/oculus/internal/logging"
	"github.com/ericx-x/oculus/internal/watcher"
)

const (
	usage string = `usage: oculus <command>

commands:
  init     - Create a new default configuration file
  run      - Start monitoring in the foreground
  start    - Start monitoring in the background as a daemon
  stop     - Stop the running background daemon
  status   - Check status of the background daemon
  restart  - Restart the background daemon
`
)

// runWatcher starts the filesystem watcher loop until the context is cancelled.
func runWatcher(ctx context.Context, conf *config.Config, logger *slog.Logger) error {
	w, err := watcher.NewWatcher(logger)
	if err != nil {
		return fmt.Errorf("failed to create watcher: %w", err)
	}
	defer w.Close()

	names := make([]string, len(conf.Rules))
	for i, r := range conf.Rules {
		names[i] = r.Name
	}
	logger.Info("monitor started",
		"event", "monitor_started",
		"rules", len(conf.Rules),
		"rule_names", names,
	)

	var wg sync.WaitGroup
	wg.Add(1)
	if err := w.Start(conf, ctx, &wg); err != nil {
		return err
	}

	<-ctx.Done()
	wg.Wait()
	logger.Info("monitor stopped", "event", "monitor_stopped")
	return nil
}

func main() {
	args := os.Args

	if len(args) == 1 {
		fmt.Fprintf(os.Stderr, "%s", usage)
		os.Exit(1)
	}

	switch args[1] {
	case "init":
		if err := config.GenerateNewConfig(); err != nil {
			log.Fatalf("Failed to generate configuration: %v\n", err)
		}
		fmt.Println("Configuration file oculus.yaml created successfully.")

	case "start":
		conf, err := config.ProcessConfigFile()
		if err != nil {
			log.Fatalf("Configuration error: %v\n", err)
		}

		d := daemon.NewDaemon(conf.Daemon)
		pid, err := d.StartBackground(os.Args[0], []string{"run"})
		if err != nil {
			log.Fatalf("Failed to start daemon: %v\n", err)
		}
		fmt.Printf("Oculus daemon started successfully (PID %d).\n", pid)

	case "stop":
		conf, err := config.ProcessConfigFile()
		if err != nil {
			log.Fatalf("Configuration error: %v\n", err)
		}

		d := daemon.NewDaemon(conf.Daemon)
		if err := d.Stop(); err != nil {
			log.Fatalf("Failed to stop daemon: %v\n", err)
		}
		fmt.Println("Oculus daemon stopped successfully.")

	case "status":
		conf, err := config.ProcessConfigFile()
		if err != nil {
			log.Fatalf("Configuration error: %v\n", err)
		}

		d := daemon.NewDaemon(conf.Daemon)
		status, pid, err := d.Status()
		if err != nil {
			log.Fatalf("Failed to get status: %v\n", err)
		}
		if status == "running" {
			fmt.Printf("Oculus daemon is running (PID %d).\n", pid)
		} else {
			fmt.Println("Oculus daemon is stopped.")
		}

	case "restart":
		conf, err := config.ProcessConfigFile()
		if err != nil {
			log.Fatalf("Configuration error: %v\n", err)
		}

		d := daemon.NewDaemon(conf.Daemon)
		pid, err := d.Restart(os.Args[0], []string{"run"})
		if err != nil {
			log.Fatalf("Failed to restart daemon: %v\n", err)
		}
		fmt.Printf("Oculus daemon restarted successfully (PID %d).\n", pid)

	case "run":
		conf, err := config.ProcessConfigFile()
		if err != nil {
			log.Fatalf("Configuration error: %v\n", err)
		}

		logger, closer, err := logging.New(conf.Logging, conf.Daemon.WorkDir)
		if err != nil {
			log.Fatalf("Logging configuration error: %v\n", err)
		}
		if closer != nil {
			defer closer.Close()
		}

		d := daemon.NewDaemon(conf.Daemon)

		// If daemon is enabled in config and this process is not the daemon child, launch in background
		if conf.Daemon.Enabled && !daemon.IsDaemonChild() {
			pid, err := d.StartBackground(os.Args[0], []string{"run"})
			if err != nil {
				log.Fatalf("Failed to start background daemon: %v\n", err)
			}
			fmt.Printf("Oculus daemon started successfully in background (PID %d).\n", pid)
			return
		}

		// Run foreground (or daemon child)
		if err := d.RunForeground(context.Background(), func(ctx context.Context) error {
			return runWatcher(ctx, conf, logger)
		}); err != nil {
			log.Fatalf("Execution error: %v\n", err)
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknowns command: %s\n\n%s", args[1], usage)
		os.Exit(1)
	}
}
