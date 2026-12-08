# Oculus

> *Oculus* means "eye" in Latin.

Oculus is a rule-driven filesystem watcher written in Go. It watches the paths described by glob patterns in `oculus.yaml` and runs shell commands when matching files are created, modified, renamed, or deleted. It runs in the foreground or as a background daemon, and can write structured, rotating logs.

## Why Oculus?

- **Declarative rules** — define what to watch and what to run in a single YAML file.
- **Glob-based scanning** — watch roots are derived automatically from rule patterns (for example `./internal/**/*.go` watches `./internal`).
- **Event filtering** — react only to `create`, `modify`, `rename`, or `delete` events.
- **Debouncing** — collapse bursts of filesystem events into a single command execution.
- **Command timeouts** — stop long-running or stuck commands with `timeout_seconds`.
- **Ignore patterns** — exclude directories and files such as `.git`, `node_modules`, or `*.tmp`.
- **Daemon lifecycle** — start, stop, restart, and query a detached background process via PID file.
- **Structured logging** — JSON or text output on stdout, or size-based rotating log files with optional compression.
- **Unexpected-change rules** — flag suspicious changes with `unexpected: true` without running a command.

## Requirements

- Go 1.25 or newer (see [`go.mod`](go.mod))
- Linux, macOS, or Windows (the daemon process management has OS-specific implementations)

## Installation

Build from source:

```bash
git clone https://github.com/ericx-x/oculus.git
cd oculus
make build
```

The binary is written to `./bin/oculus`. Add that directory to your `PATH`, or invoke it with its full path.

## Quick start

1. Generate a default configuration:

   ```bash
   ./bin/oculus init
   ```

2. Edit `oculus.yaml` to match your project. A minimal configuration:

   ```yaml
   daemon:
     enabled: false
     pid_file: "./.oculus.pid"
     work_dir: "."

   rules:
     - name: "Go Hot-Reload"
       enabled: true
       pattern: "./internal/**/*.go"
       events: ["modify", "create"]
       debounce_ms: 300
       command: "go build ./..."
       timeout_seconds: 30

   ignore:
     - "**/.git/**"
     - "**/node_modules/**"
     - "**/*.tmp"
   ```

3. Run the watcher in the foreground:

   ```bash
   ./bin/oculus run
   ```

   Or run it in the background as a daemon:

   ```bash
   ./bin/oculus start
   ./bin/oculus status
   ./bin/oculus stop
   ```

When a rule matches, Oculus logs an event and executes its command:

```json
{"time":"...","level":"INFO","msg":"rule matched","event":"rule_matched","rule":"Go Hot-Reload","file":"internal/config/config.go"}
```

## CLI commands

| Command   | Description                                      |
| --------- | ------------------------------------------------ |
| `init`    | Create a default `oculus.yaml` configuration file. |
| `run`     | Start monitoring in the foreground.              |
| `start`   | Start monitoring in the background as a daemon.  |
| `stop`    | Stop the running background daemon.              |
| `status`  | Check whether the background daemon is running.  |
| `restart` | Restart the background daemon.                   |

Oculus reads `./oculus.yaml` from the current working directory. The daemon's working directory can be changed with `daemon.work_dir`.

## Configuration

Oculus requires at least one rule. Each rule combines a glob `pattern`, the `events` that trigger it, and the `command` to execute. See [`docs/CONFIG.md`](docs/CONFIG.md) for the full configuration reference, including logging rotation, daemon settings, and the planned notifications block.

> [!NOTE]
> Notifications are defined in the configuration schema but are not implemented yet.

## How it works

```
oculus.yaml ──► config parser ──► watcher (fsnotify)
                                      │
                          glob match + event filter
                                      │
                                 debounce timer
                                      │
                                  runner (exec)
```

1. Rules are parsed and validated (glob syntax, required command, ignore patterns).
2. Watch roots are derived from the non-glob prefix of each rule pattern and registered recursively with `fsnotify`.
3. Incoming events are filtered by ignore patterns, event type, and glob match.
4. A per-rule debounce timer delays execution until the event burst settles.
5. The runner executes the command with an optional timeout, replacing any still-running previous execution.

## Development

```bash
make build      # Build ./bin/oculus
make run        # Build and run in the foreground
make test       # Run the test suite
make build-all  # Cross-compile for Linux, Windows, and macOS
make deps       # Download dependencies
make clean      # Remove build artifacts
```

Project layout:

```
core/oculus/       CLI entry point
internal/config/   YAML parsing and validation
internal/watcher/  fsnotify loop, rule matching, ignore logic
internal/runner/   Command execution and timeouts
internal/daemon/   Background process and PID management
internal/logging/  Structured logging and rotation
docs/              Configuration documentation
```

## Getting help

- Configuration reference: [`docs/CONFIG.md`](docs/CONFIG.md)
- Questions and bug reports: [GitHub Issues](https://github.com/ericx-x/oculus/issues)

## Contributing

Contributions are welcome. Fork the repository, create a topic branch, keep changes focused, and open a pull request with a clear description of the behavior change and how it was verified. Please run `make test` before submitting.

Maintained by [@ericx-x](https://github.com/ericx-x).
