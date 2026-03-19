package yazip

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShouldExtract(t *testing.T) {
	info := fileInfoForFilterTests(t)

	t.Run("ignore exact match", func(t *testing.T) {
		cfg := applyOptions([]Option{WithIgnore("a.txt")})

		assert.False(t, shouldExtract("a.txt", info, cfg))
		assert.True(t, shouldExtract("b.txt", info, cfg))
	})

	t.Run("ignore prefix on base name", func(t *testing.T) {
		cfg := applyOptions([]Option{WithIgnorePrefix("simple")})

		assert.False(t, shouldExtract("nested/simple_file.txt", info, cfg))
		assert.True(t, shouldExtract("nested/other.txt", info, cfg))
	})

	t.Run("ignore regex", func(t *testing.T) {
		cfg := applyOptions([]Option{WithIgnoreRegex(`.*\.tmp$`)})

		assert.False(t, shouldExtract("cache.tmp", info, cfg))
		assert.True(t, shouldExtract("cache.txt", info, cfg))
	})

	t.Run("only exact allowlist", func(t *testing.T) {
		cfg := applyOptions([]Option{WithOnly("allowed.txt")})

		assert.True(t, shouldExtract("allowed.txt", info, cfg))
		assert.False(t, shouldExtract("blocked.txt", info, cfg))
	})

	t.Run("only regex allowlist", func(t *testing.T) {
		cfg := applyOptions([]Option{WithOnlyRegex(`^docs/.*\.md$`)})

		assert.True(t, shouldExtract("docs/readme.md", info, cfg))
		assert.False(t, shouldExtract("docs/readme.txt", info, cfg))
	})

	t.Run("custom filter callback", func(t *testing.T) {
		cfg := applyOptions([]Option{WithFilter(func(entryPath string, _ os.FileInfo) bool {
			return entryPath != "deny.txt"
		})})

		assert.False(t, shouldExtract("deny.txt", info, cfg))
		assert.True(t, shouldExtract("allow.txt", info, cfg))
	})

	t.Run("ignore wins over only allowlist", func(t *testing.T) {
		cfg := applyOptions([]Option{
			WithIgnore("same.txt"),
			WithOnly("same.txt"),
		})

		assert.False(t, shouldExtract("same.txt", info, cfg))
	})
}

func TestMatchesAnyRegex(t *testing.T) {
	assert.False(t, matchesAnyRegex("", []string{`^a$`}))
	assert.False(t, matchesAnyRegex("abc", nil))
	assert.False(t, matchesAnyRegex("abc", []string{}))
	assert.True(t, matchesAnyRegex("foo", []string{"[", `^foo$`}))
	assert.False(t, matchesAnyRegex("bar", []string{"[", `^foo$`}))
}

func TestHasIgnoredPrefix(t *testing.T) {
	assert.False(t, hasIgnoredPrefix("", []string{"."}))
	assert.True(t, hasIgnoredPrefix(filepath.Join("nested", ".DS_Store"), []string{"."}))
	assert.True(t, hasIgnoredPrefix(filepath.Join("nested", "__MACOSX_file"), []string{"__MACOSX"}))
	assert.False(t, hasIgnoredPrefix(filepath.Join("nested", "file.txt"), []string{".", "__MACOSX"}))
}

func fileInfoForFilterTests(t *testing.T) os.FileInfo {
	t.Helper()

	path := filepath.Join(t.TempDir(), "dummy.txt")
	err := os.WriteFile(path, []byte("x"), 0o644)
	if err != nil {
		t.Fatalf("write dummy file: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat dummy file: %v", err)
	}

	return info
}
