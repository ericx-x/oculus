package watcher

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// IsIgnored checks whether targetPath matches any of the ignore glob patterns.
// It handles directory pruning patterns (e.g., "**/.git/**", "**/node_modules/**"),
// file patterns (e.g., "**/*.tmp", "*.log"), ancestor directories, and relative/absolute paths.
func IsIgnored(targetPath string, isDir bool, ignorePatterns []string) bool {
	if len(ignorePatterns) == 0 || targetPath == "" {
		return false
	}

	cleanPath := filepath.ToSlash(filepath.Clean(targetPath))
	cleanPath = strings.TrimPrefix(cleanPath, "./")
	if cleanPath == "." || cleanPath == "" {
		return false
	}

	// Prepare relative path to working directory if targetPath is absolute
	var relPath string
	if filepath.IsAbs(targetPath) {
		if wd, err := os.Getwd(); err == nil {
			if r, err := filepath.Rel(wd, targetPath); err == nil && !strings.HasPrefix(r, "..") {
				relPath = filepath.ToSlash(filepath.Clean(r))
				relPath = strings.TrimPrefix(relPath, "./")
			}
		}
	}

	for _, rawPat := range ignorePatterns {
		pat := strings.TrimSpace(rawPat)
		if pat == "" {
			continue
		}
		pat = filepath.ToSlash(pat)
		pat = strings.TrimPrefix(pat, "./")

		if matchSinglePattern(pat, cleanPath, isDir) {
			return true
		}

		if relPath != "" && matchSinglePattern(pat, relPath, isDir) {
			return true
		}
	}

	return false
}

// matchSinglePattern evaluates whether a single pattern matches the given path or its ancestors.
func matchSinglePattern(pattern, p string, isDir bool) bool {
	if p == "" || p == "." {
		return false
	}

	// Check if path directly matches
	if matchCandidate(pattern, p, isDir) {
		return true
	}

	// Check if any ancestor directory matches the pattern
	ancestors := getAncestors(p)
	for _, anc := range ancestors {
		if matchCandidate(pattern, anc, true) {
			return true
		}
	}

	return false
}

// matchCandidate tests if a single path candidate matches a pattern.
func matchCandidate(pattern, p string, isDir bool) bool {
	if p == "" || p == "." {
		return false
	}

	baseName := filepath.Base(p)

	// 1. Direct glob match
	if matched, err := doublestar.Match(pattern, p); err == nil && matched {
		return true
	}

	// 2. Pattern ending with /** (e.g., "**/.git/**", "**/node_modules/**")
	if strings.HasSuffix(pattern, "/**") {
		basePat := strings.TrimSuffix(pattern, "/**")
		if matched, err := doublestar.Match(basePat, p); err == nil && matched {
			return true
		}
		if matched, err := doublestar.Match(basePat, baseName); err == nil && matched {
			return true
		}
		if isDir {
			if matched, err := doublestar.Match(pattern, p+"/sub"); err == nil && matched {
				return true
			}
		}
	}

	// 3. Pattern ending with /* (e.g., "build/*", "temp/*")
	if strings.HasSuffix(pattern, "/*") {
		basePat := strings.TrimSuffix(pattern, "/*")
		if matched, err := doublestar.Match(basePat, p); err == nil && matched {
			return true
		}
		if matched, err := doublestar.Match(basePat, baseName); err == nil && matched {
			return true
		}
		if isDir {
			if matched, err := doublestar.Match(pattern, p+"/sub"); err == nil && matched {
				return true
			}
		}
	}

	// 4. Simple pattern without slashes (e.g., ".git", "node_modules", "*.tmp")
	if !strings.Contains(pattern, "/") {
		if matched, err := doublestar.Match(pattern, baseName); err == nil && matched {
			return true
		}
		if matched, err := doublestar.Match("**/" + pattern, p); err == nil && matched {
			return true
		}
		if matched, err := doublestar.Match("**/" + pattern + "/**", p); err == nil && matched {
			return true
		}
	}

	return false
}

// getAncestors returns all ancestor directory paths for a given slash-separated path.
func getAncestors(p string) []string {
	parts := strings.Split(p, "/")
	if len(parts) <= 1 {
		return nil
	}
	var ancestors []string
	var current string
	for i := 0; i < len(parts)-1; i++ {
		if current == "" {
			current = parts[i]
		} else {
			current = current + "/" + parts[i]
		}
		if current != "" && current != "." {
			ancestors = append(ancestors, current)
		}
	}
	return ancestors
}
