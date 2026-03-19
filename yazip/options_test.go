package yazip

import (
	"io"
	"io/fs"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefaultOptions(t *testing.T) {
	cfg := defaultOptions()

	assert.Equal(t, "", cfg.destination)
	assert.False(t, cfg.createDir)
	assert.NotNil(t, cfg.ignore)
	assert.NotNil(t, cfg.only)
	assert.Equal(t, OverwriteAlways, cfg.overwrite)
	assert.Nil(t, cfg.logger)
}

func TestApplyOptionsHandlesNilAndOrder(t *testing.T) {
	cfg := applyOptions([]Option{
		WithDestination("first"),
		nil,
		WithDestination("second"),
	})

	assert.Equal(t, "second", cfg.destination)
}

func TestWithIgnoreAndWithOnlyNormalizeAndSkipEmpty(t *testing.T) {
	cfg := applyOptions([]Option{
		WithIgnore(" foo/../bar.txt ", "", " ", "."),
		WithOnly(" ./allowed.txt ", "", " ", "."),
	})

	assert.Len(t, cfg.ignore, 1)
	assert.True(t, cfg.ignore["bar.txt"])

	assert.Len(t, cfg.only, 1)
	assert.True(t, cfg.only["allowed.txt"])
}

func TestWithPatternOptionsSkipEmpty(t *testing.T) {
	cfg := applyOptions([]Option{
		WithIgnorePrefix("", ".", "__MACOSX"),
		WithIgnoreRegex("", `^tmp/`),
		WithOnlyRegex("", `\.txt$`),
	})

	assert.Equal(t, []string{".", "__MACOSX"}, cfg.ignorePrefixes)
	assert.Equal(t, []string{`^tmp/`}, cfg.ignoreRegexes)
	assert.Equal(t, []string{`\.txt$`}, cfg.onlyRegexes)
}

func TestWithFlagsAndLimitsAndLogger(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mode := fs.FileMode(0o700)
	filter := func(path string, _ fs.FileInfo) bool {
		return path != ""
	}

	cfg := applyOptions([]Option{
		WithFilter(filter),
		WithFlatten(),
		WithOverwrite(OverwriteNever),
		WithMaxTotalSize(-10),
		WithMaxFiles(-3),
		WithPreservePermissions(),
		WithMode(mode),
		WithLogger(logger),
	})

	assert.NotNil(t, cfg.filterFn)
	assert.True(t, cfg.flatten)
	assert.Equal(t, OverwriteNever, cfg.overwrite)
	assert.Equal(t, int64(0), cfg.maxTotalSize)
	assert.Equal(t, 0, cfg.maxFiles)
	assert.True(t, cfg.preservePermissions)
	if assert.NotNil(t, cfg.mode) {
		assert.Equal(t, mode, *cfg.mode)
	}
	assert.Same(t, logger, cfg.logger)
}

func TestWithCreateDirAndWithDestination(t *testing.T) {

	cfg := applyOptions([]Option{
		WithDestination("/tmp/out"),
		WithCreateDir(),
	})

	assert.Equal(t, "/tmp/out", cfg.destination)
	assert.True(t, cfg.createDir)
}
