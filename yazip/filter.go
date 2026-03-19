package yazip

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
)

// shouldExtract reports whether an entry should be extracted.
//
// Evaluation order is strict and short-circuited:
//  1. Ignore exact match.
//  2. Ignore prefix match.
//  3. Ignore regex match.
//  4. Only exact allowlist.
//  5. Only regex allowlist.
//  6. Custom filter callback.
func shouldExtract(entryPath string, info fs.FileInfo, opts *options) bool {
	if opts.ignore[entryPath] {
		return false
	}

	if hasIgnoredPrefix(entryPath, opts.ignorePrefixes) {
		return false
	}

	if matchesAnyRegex(entryPath, opts.ignoreRegexes) {
		return false
	}

	if len(opts.only) > 0 && !opts.only[entryPath] {
		return false
	}

	if len(opts.onlyRegexes) > 0 && !matchesAnyRegex(entryPath, opts.onlyRegexes) {
		return false
	}

	if opts.filterFn != nil && !opts.filterFn(entryPath, info) {
		return false
	}

	return true
}

// matchesAnyRegex reports whether path matches at least one regex pattern.
func matchesAnyRegex(path string, patterns []string) bool {
	if len(patterns) == 0 || path == "" {
		return false
	}

	for _, pattern := range patterns {
		matched, err := regexp.MatchString(pattern, path)
		if err != nil {
			continue
		}
		if matched {
			return true
		}
	}
	return false
}

// hasIgnoredPrefix reports whether any component in path starts with a prefix.
func hasIgnoredPrefix(path string, prefixes []string) bool {
	if len(prefixes) == 0 || path == "" {
		return false
	}

	base := filepath.Base(path)

	for _, prefix := range prefixes {
		if prefix == "" {
			continue
		}
		if strings.HasPrefix(base, prefix) {
			return true
		}
	}
	return false
}
