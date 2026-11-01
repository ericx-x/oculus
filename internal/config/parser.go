package config

import (
	"fmt"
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

// RuleConfig defines a file pattern, the events that trigger it, and the command to run.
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
// Rules are the sole API for defining what to watch and what to execute on changes.
type Config struct {
	Daemon        DaemonConfig        `yaml:"daemon,omitempty"`
	Rules         []RuleConfig        `yaml:"rules"`
	Ignore        []string            `yaml:"ignore,omitempty"`
	Logging       LoggingConfig       `yaml:"logging,omitempty"`
	Notifications NotificationsConfig `yaml:"notifications,omitempty"`
}

// unmarshallYAMLContent parses raw YAML bytes and validates the configuration fields.
func unmarshallYAMLContent(bf []byte, n int) (*Config, error) {
	conf := Config{}

	if err := yaml.Unmarshal(bf[:n], &conf); err != nil {
		return nil, err
	}

	if len(conf.Rules) == 0 {
		return nil, fmt.Errorf("at least one rule is required")
	}

	for _, rule := range conf.Rules {
		// Skip validation for disabled rules; the watcher ignores them at runtime.
		if !rule.Enabled {
			continue
		}
		if strings.TrimSpace(rule.Pattern) == "" {
			return nil, fmt.Errorf("rule %q: pattern is required", rule.Name)
		}
		if !doublestar.ValidatePattern(rule.Pattern) {
			return nil, fmt.Errorf("rule %q: invalid pattern %q: bad glob pattern", rule.Name, rule.Pattern)
		}
		if !rule.Unexpected && strings.TrimSpace(rule.Command) == "" {
			return nil, fmt.Errorf("rule %q: command is required (or set unexpected: true)", rule.Name)
		}
	}

	for _, pattern := range conf.Ignore {
		if strings.TrimSpace(pattern) == "" {
			return nil, fmt.Errorf("invalid ignore pattern: empty pattern")
		}
		if !doublestar.ValidatePattern(pattern) {
			return nil, fmt.Errorf("invalid ignore pattern %q: bad glob pattern", pattern)
		}
	}

	return &conf, nil
}
