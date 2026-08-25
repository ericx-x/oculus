package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"gopkg.in/yaml.v3"
)

// ScanConfig defines the target directories and files to scan, as well as globs to ignore.
type ScanConfig struct {
	Directories []string `yaml:"directories,omitempty"`
	Files       []string `yaml:"files,omitempty"`
	Ignore      []string `yaml:"ignore,omitempty"`
}

// DaemonConfig controls background process execution and session decoupling.
type DaemonConfig struct {
	Enabled bool   `yaml:"enabled"`
	PIDFile string `yaml:"pid_file"`
	WorkDir string `yaml:"work_dir"`
}

// RotationConfig configures log rotation settings.
type RotationConfig struct {
	MaxSizeMB  int  `yaml:"max_size_mb"`
	MaxBackups int  `yaml:"max_backups"`
	Compress   bool `yaml:"compress"`
}

// LoggingConfig configures event tracking, output formats, and process identification.
type LoggingConfig struct {
	Enabled    bool           `yaml:"enabled"`
	Path       string         `yaml:"path"`
	Level      string         `yaml:"level"`
	Format     string         `yaml:"format"`
	IncludePID bool           `yaml:"include_pid"`
	Rotation   RotationConfig `yaml:"rotation"`
}

// RuleConfig defines file patterns, system event triggers, and commands to execute.
type RuleConfig struct {
	Name           string   `yaml:"name"`
	Enabled        bool     `yaml:"enabled"`
	Pattern        string   `yaml:"pattern"`
	Events         []string `yaml:"events"`
	DebounceMS     int      `yaml:"debounce_ms"`
	Command        string   `yaml:"command"`
	TimeoutSeconds int      `yaml:"timeout_seconds"`
	Unexpected     bool     `yaml:"unexpected"`
}

// EmailConfig configures email notification dispatchers.
type EmailConfig struct {
	Enabled  bool     `yaml:"enabled"`
	SMTPHost string   `yaml:"smtp_host"`
	SMTPPort int      `yaml:"smtp_port"`
	Username string   `yaml:"username"`
	Password string   `yaml:"password"`
	From     string   `yaml:"from"`
	To       []string `yaml:"to"`
}

// WebhookConfig configures webhook notification dispatchers.
type WebhookConfig struct {
	Name    string `yaml:"name"`
	Enabled bool   `yaml:"enabled"`
	URL     string `yaml:"url"`
}

// NotificationsConfig configures dispatchers for security alerts or unexpected file mutations.
type NotificationsConfig struct {
	Enabled   bool            `yaml:"enabled"`
	TriggerOn string          `yaml:"trigger_on"`
	Email     EmailConfig     `yaml:"email"`
	Webhooks  []WebhookConfig `yaml:"webhooks"`
}

// Config holds the complete Oculus configuration settings.
type Config struct {
	ToScan        ScanConfig          `yaml:"to-scan"`
	Daemon        DaemonConfig        `yaml:"daemon,omitempty"`
	Logging       LoggingConfig       `yaml:"logging,omitempty"`
	Rules         []RuleConfig        `yaml:"rules,omitempty"`
	Notifications NotificationsConfig `yaml:"notifications,omitempty"`

	// Legacy configuration fields
	Extensions []string `yaml:"extensions,omitempty"`
	IgnoreDir  []string `yaml:"ignore-dir,omitempty"`
	Command    []string `yaml:"command,omitempty"`
}

// unmarshallYAMLContent parses raw YAML bytes and validates the configuration fields.
func unmarshallYAMLContent(bf []byte, n int) (*Config, error) {
	conf := Config{}

	if err := yaml.Unmarshal(bf[:n], &conf); err != nil {
		return nil, err
	}

	if len(conf.ToScan.Directories) == 0 && len(conf.ToScan.Files) == 0 {
		return nil, fmt.Errorf("at least one directory or file to scan is needed")
	}

	for _, dir := range conf.ToScan.Directories {
		if dir == "" {
			return nil, fmt.Errorf("invalid path: empty directory path")
		}
		info, err := os.Stat(dir)
		if err != nil {
			return nil, fmt.Errorf("invalid path %v: %w", dir, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("invalid path %v: expected a directory", dir)
		}
	}

	for _, file := range conf.ToScan.Files {
		if file == "" {
			return nil, fmt.Errorf("invalid path: empty file path")
		}
		info, err := os.Stat(file)
		if err != nil {
			return nil, fmt.Errorf("invalid path %v: %w", file, err)
		}
		if info.IsDir() {
			return nil, fmt.Errorf("invalid path %v: expected a file", file)
		}
	}

	for _, pattern := range conf.ToScan.Ignore {
		if strings.TrimSpace(pattern) == "" {
			return nil, fmt.Errorf("invalid ignore pattern: empty pattern")
		}
		if !doublestar.ValidatePattern(pattern) {
			return nil, fmt.Errorf("invalid ignore pattern %q: bad glob pattern", pattern)
		}
	}

	for _, rule := range conf.Rules {
		if rule.Pattern != "" && !doublestar.ValidatePattern(rule.Pattern) {
			return nil, fmt.Errorf("invalid rule pattern %q: bad glob pattern", rule.Pattern)
		}
	}

	if len(conf.Rules) == 0 && len(conf.Extensions) == 0 {
		return nil, fmt.Errorf("at least one file extension is needed")
	}

	if len(conf.Rules) == 0 && len(conf.Command) == 0 {
		return nil, fmt.Errorf("command is needed for reactions")
	}

	return &conf, nil
}
