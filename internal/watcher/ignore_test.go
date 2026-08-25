package watcher

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsIgnored(t *testing.T) {
	ignorePatterns := []string{
		"**/.git/**",
		"**/node_modules/**",
		"**/*.tmp",
		"*.log",
		"build/*",
	}

	tests := []struct {
		name     string
		path     string
		isDir    bool
		expected bool
	}{
		// Git directory and contents
		{"Root .git dir", ".git", true, true},
		{"Root .git with slash", "./.git", true, true},
		{"Sub .git dir", "src/.git", true, true},
		{"File inside root .git", ".git/config", false, true},
		{"File inside sub .git", "src/.git/HEAD", false, true},
		{"Deep file inside .git", "a/b/c/.git/objects/abc", false, true},

		// node_modules directory and contents
		{"Root node_modules dir", "node_modules", true, true},
		{"Sub node_modules dir", "web/frontend/node_modules", true, true},
		{"File inside node_modules", "node_modules/express/index.js", false, true},
		{"Deep file in nested node_modules", "web/node_modules/pkg/lib/index.js", false, true},
		{"File named node_modules.js", "node_modules.js", false, false},

		// .tmp extension
		{"Root tmp file", "test.tmp", false, true},
		{"Nested tmp file", "sub/dir/output.tmp", false, true},
		{"Tmp file with prefix", "a/b/c/cache_123.tmp", false, true},
		{"File with tmp in name but not ext", "test.tmp.go", false, false},

		// *.log pattern
		{"Root log file", "app.log", false, true},
		{"Nested log file", "logs/error.log", false, true},

		// build/* pattern
		{"File in build dir", "build/binary", false, true},
		{"Sub dir in build dir", "build/assets", true, true},

		// Normal project files (should NOT be ignored)
		{"Root go file", "main.go", false, false},
		{"Nested go file", "internal/config/config.go", false, false},
		{"Dockerfile", "Dockerfile", false, false},
		{"Source directory", "src", true, false},
		{"Internal directory", "internal", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsIgnored(tt.path, tt.isDir, ignorePatterns)
			if got != tt.expected {
				t.Errorf("IsIgnored(%q, isDir=%v) = %v; want %v", tt.path, tt.isDir, got, tt.expected)
			}
		})
	}
}

func TestIsIgnored_AbsolutePath(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working dir: %v", err)
	}

	ignorePatterns := []string{
		"**/.git/**",
		"**/node_modules/**",
		"**/*.tmp",
	}

	absGit := filepath.Join(wd, ".git")
	absGitFile := filepath.Join(wd, ".git", "config")
	absTmpFile := filepath.Join(wd, "src", "file.tmp")
	absGoFile := filepath.Join(wd, "src", "main.go")

	if !IsIgnored(absGit, true, ignorePatterns) {
		t.Errorf("expected abs .git dir %q to be ignored", absGit)
	}
	if !IsIgnored(absGitFile, false, ignorePatterns) {
		t.Errorf("expected abs .git file %q to be ignored", absGitFile)
	}
	if !IsIgnored(absTmpFile, false, ignorePatterns) {
		t.Errorf("expected abs tmp file %q to be ignored", absTmpFile)
	}
	if IsIgnored(absGoFile, false, ignorePatterns) {
		t.Errorf("expected abs go file %q NOT to be ignored", absGoFile)
	}
}

func TestIsIgnored_EmptyInputs(t *testing.T) {
	if IsIgnored("", false, []string{"**/.git/**"}) {
		t.Errorf("expected empty path to return false")
	}
	if IsIgnored("src/main.go", false, nil) {
		t.Errorf("expected nil ignore list to return false")
	}
	if IsIgnored("src/main.go", false, []string{}) {
		t.Errorf("expected empty ignore list to return false")
	}
	if IsIgnored("src/main.go", false, []string{""}) {
		t.Errorf("expected list with empty pattern to return false")
	}
}
