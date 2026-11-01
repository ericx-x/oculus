## Basic configuration: file oculus.yaml

Oculus requires a structured `oculus.yaml` configuration file to define automation rules, set execution triggers, configure background daemon behavior, manage audit logs, and dispatch alerts.

`rules:` The primary configuration block. Each rule defines a glob pattern to watch, the filesystem events that trigger it, an optional debounce delay, and the command to execute:
```yaml
rules:
  - name: "Go Hot-Reload"
    enabled: true
    pattern: "./internal/**/*.go"   # Glob drives both watching and event filtering
    events: ["modify", "create"]    # Supported: modify, create, delete, rename
    debounce_ms: 300                # Wait 300ms after last event before running
    command: "go build -o ./bin/app ./core/oculus/main.go"
    timeout_seconds: 30

  - name: "Docker Image Rebuild"
    enabled: true
    pattern: "**/Dockerfile*"
    events: ["modify"]
    debounce_ms: 1000
    command: "docker build -t my-app:latest ."
    timeout_seconds: 120

  - name: "Security Watcher (Unexpected File Modification)"
    enabled: true
    pattern: "config/**/*.env"
    events: ["modify", "delete"]
    debounce_ms: 0                  # Trigger immediately
    unexpected: true                # Mark change as suspicious; bypasses command execution
```

> [!NOTE]
> The `pattern` field drives both **which directories are registered with the OS watcher** and **which events trigger the rule**. No separate `to-scan` block is needed.

`ignore:` Top-level list of glob patterns excluded from all rules before any matching occurs:
```yaml
ignore:
  - "**/.git/**"
  - "**/node_modules/**"
  - "**/*.tmp"
```

`daemon:` Controls background process execution and session decoupling:
```yaml
daemon:
  enabled: true         # Run in background when launching 'oculus start'
  pid_file: "./.oculus.pid" # Path where the process PID is stored
  work_dir: "."         # Execution root directory
```

`logging:` Configures event tracking, output formats, and process identification:
```yaml
logging:
  enabled: true
  path: "./logs/oculus.log" # Log output file path
  level: "info"         # Log level: debug, info, warn, error
  format: "json"        # Format style: json or text
  include_pid: true     # Attempt kernel extraction (eBPF/ETW) to attach triggering PID
  rotation:
    max_size_mb: 10     # Max size per file before rotating
    max_backups: 5      # Retain up to 5 archived logs
    compress: true      # Compress archived logs (.gz)
```

> [!NOTE]
> Future implementations are `notifications`

`notifications:` Configures dispatchers for security alerts or unexpected file mutations:
```yaml
notifications:
  enabled: true
  trigger_on: "unexpected" # Triggers: unexpected, error, all

  email:
    enabled: false
    smtp_host: "smtp.gmail.com"
    smtp_port: 587
    username: "alerts@example.com"
    password: "${SMTP_PASSWORD}" # Reads value from system environment variables
    from: "Oculus Alerts <alerts@example.com>"
    to:
      - "admin@example.com"

  webhooks:
    - name: "Slack Security Channel"
      enabled: false
      url: "https://hooks.slack.com/services/XXX/YYY/ZZZ"
```
