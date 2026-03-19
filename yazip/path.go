package yazip

import (
	"fmt"
	"path/filepath"
	"strings"
)

// validatePath joins destination and archive entry path and rejects zip-slip traversal.
func validatePath(destDir, entryPath string) (string, error) {
	destAbs, err := filepath.Abs(destDir)
	if err != nil {
		return "", fmt.Errorf("resolve destination path: %w", err)
	}
	if filepath.IsAbs(entryPath) {
		return "", fmt.Errorf("absolute entry path is not allowed: %q", entryPath)
	}

	targetAbs, err := filepath.Abs(filepath.Join(destAbs, entryPath))
	if err != nil {
		return "", fmt.Errorf("resolve target path: %w", err)
	}

	rel, err := filepath.Rel(destAbs, targetAbs)
	if err != nil {
		return "", fmt.Errorf("compute relative path: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path traversal detected: %q resolves outside destination %q", entryPath, destDir)
	}

	return targetAbs, nil
}

// normalizeEntryPath converts slash-separated archive paths into clean OS paths.
func normalizeEntryPath(path string) string {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return ""
	}
	cleaned := filepath.Clean(trimmed)
	if cleaned == "." {
		return ""
	}
	return cleaned
}
