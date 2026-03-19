package yazip

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidatePath(t *testing.T) {
	destDir := t.TempDir()

	t.Run("safe relative path", func(t *testing.T) {
		resolved, err := validatePath(destDir, "folder/file.txt")

		assert.NoError(t, err)
		assert.Equal(t, filepath.Join(destDir, "folder", "file.txt"), resolved)
	})

	t.Run("absolute entry path rejected", func(t *testing.T) {
		_, err := validatePath(destDir, filepath.Join(string(filepath.Separator), "etc", "passwd"))

		assert.Error(t, err)
		assert.ErrorContains(t, err, "absolute entry path is not allowed")
	})

	t.Run("path traversal rejected", func(t *testing.T) {
		_, err := validatePath(destDir, "../outside.txt")

		assert.Error(t, err)
		assert.ErrorContains(t, err, "path traversal detected")
	})

	t.Run("deep traversal rejected", func(t *testing.T) {
		_, err := validatePath(destDir, "a/../../outside.txt")

		assert.Error(t, err)
		assert.ErrorContains(t, err, "path traversal detected")
	})

	t.Run("cleaned but safe path allowed", func(t *testing.T) {
		resolved, err := validatePath(destDir, "dir/./sub/../file.txt")

		assert.NoError(t, err)
		assert.Equal(t, filepath.Join(destDir, "dir", "file.txt"), resolved)
	})
}

func TestNormalizeEntryPath(t *testing.T) {

	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty remains empty",
			input:    "",
			expected: "",
		},
		{
			name:     "spaces become empty",
			input:    "   ",
			expected: "",
		},
		{
			name:     "dot becomes empty",
			input:    ".",
			expected: "",
		},
		{
			name:     "trim and clean",
			input:    "  folder//sub/../file.txt  ",
			expected: filepath.Join("folder", "file.txt"),
		},
		{
			name:     "keep spaces in file name",
			input:    " simple file 2.txt ",
			expected: "simple file 2.txt",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, normalizeEntryPath(tc.input))
		})
	}
}
