package yazip

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const expectedFixtureContent = "SIMPLE FILE"

func TestExtractSimpleZipHappyPath(t *testing.T) {
	destination := t.TempDir()
	err := Extract(context.Background(), fixtureZipPath(t, "simple.zip"), WithDestination(destination))

	assert.NoError(t, err)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file.txt"), expectedFixtureContent)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file 2.txt"), expectedFixtureContent)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file 3.txt"), expectedFixtureContent)
}

func TestExtractNestedZipHappyPath(t *testing.T) {

	destination := t.TempDir()
	err := Extract(context.Background(), fixtureZipPath(t, "nested.zip"), WithDestination(destination))

	assert.NoError(t, err)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file.txt"), expectedFixtureContent)
	assertExtractedFileContent(t, filepath.Join(destination, "inside folder", "simple_file 2.txt"), expectedFixtureContent)
	assertExtractedFileContent(t, filepath.Join(destination, "inside folder", "simple_file 3.txt"), expectedFixtureContent)
}

func TestExtractWithCreateDir(t *testing.T) {

	root := t.TempDir()
	err := Extract(context.Background(), fixtureZipPath(t, "simple.zip"), WithDestination(root), WithCreateDir())

	assert.NoError(t, err)
	createdDir := filepath.Join(root, "simple")
	assertPathIsDir(t, createdDir)
	assertExtractedFileContent(t, filepath.Join(createdDir, "simple_file.txt"), expectedFixtureContent)
}

func TestExtractWithFlatten(t *testing.T) {

	destination := t.TempDir()
	err := Extract(context.Background(), fixtureZipPath(t, "nested.zip"), WithDestination(destination), WithFlatten())

	assert.NoError(t, err)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file.txt"), expectedFixtureContent)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file 2.txt"), expectedFixtureContent)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file 3.txt"), expectedFixtureContent)
	assertPathDoesNotExist(t, filepath.Join(destination, "inside folder"))
}

func TestExtractWithOnly(t *testing.T) {

	destination := t.TempDir()
	err := Extract(
		context.Background(),
		fixtureZipPath(t, "simple.zip"),
		WithDestination(destination),
		WithOnly("simple_file 2.txt"),
	)

	assert.NoError(t, err)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file 2.txt"), expectedFixtureContent)
	assertPathDoesNotExist(t, filepath.Join(destination, "simple_file.txt"))
	assertPathDoesNotExist(t, filepath.Join(destination, "simple_file 3.txt"))
}

func TestExtractWithOnlyRegex(t *testing.T) {

	destination := t.TempDir()
	err := Extract(
		context.Background(),
		fixtureZipPath(t, "simple.zip"),
		WithDestination(destination),
		WithOnlyRegex(`simple_file 3\.txt$`),
	)

	assert.NoError(t, err)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file 3.txt"), expectedFixtureContent)
	assertPathDoesNotExist(t, filepath.Join(destination, "simple_file.txt"))
	assertPathDoesNotExist(t, filepath.Join(destination, "simple_file 2.txt"))
}

func TestExtractWithIgnorePrefix(t *testing.T) {

	destination := t.TempDir()
	err := Extract(
		context.Background(),
		fixtureZipPath(t, "simple.zip"),
		WithDestination(destination),
		WithIgnorePrefix("simple_file 2"),
	)

	assert.NoError(t, err)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file.txt"), expectedFixtureContent)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file 3.txt"), expectedFixtureContent)
	assertPathDoesNotExist(t, filepath.Join(destination, "simple_file 2.txt"))
}

func TestExtractWithOverwriteNeverKeepsExistingFiles(t *testing.T) {

	destination := t.TempDir()
	target := filepath.Join(destination, "simple_file.txt")
	err := os.WriteFile(target, []byte("OLD"), 0o644)
	assert.NoError(t, err)

	err = Extract(
		context.Background(),
		fixtureZipPath(t, "simple.zip"),
		WithDestination(destination),
		WithOverwrite(OverwriteNever),
	)

	assert.NoError(t, err)
	assertExtractedFileContent(t, target, "OLD")
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file 2.txt"), expectedFixtureContent)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file 3.txt"), expectedFixtureContent)
}

func TestExtractWithOverwriteIfNewerSkipsWhenDestinationIsNewer(t *testing.T) {

	destination := t.TempDir()
	target := filepath.Join(destination, "simple_file.txt")
	err := os.WriteFile(target, []byte("OLD"), 0o644)
	assert.NoError(t, err)

	newerTime := time.Now().Add(24 * time.Hour)
	err = os.Chtimes(target, newerTime, newerTime)
	assert.NoError(t, err)

	err = Extract(
		context.Background(),
		fixtureZipPath(t, "simple.zip"),
		WithDestination(destination),
		WithOverwrite(OverwriteIfNewer),
	)

	assert.NoError(t, err)
	assertExtractedFileContent(t, target, "OLD")
}

func TestExtractWithOverwriteIfNewerOverwritesWhenArchiveIsNewer(t *testing.T) {

	destination := t.TempDir()
	target := filepath.Join(destination, "simple_file.txt")
	err := os.WriteFile(target, []byte("OLD"), 0o644)
	assert.NoError(t, err)

	olderTime := time.Unix(0, 0)
	err = os.Chtimes(target, olderTime, olderTime)
	assert.NoError(t, err)

	err = Extract(
		context.Background(),
		fixtureZipPath(t, "simple.zip"),
		WithDestination(destination),
		WithOverwrite(OverwriteIfNewer),
	)

	assert.NoError(t, err)
	assertExtractedFileContent(t, target, expectedFixtureContent)
}

func TestExtractMaxFilesLimit(t *testing.T) {

	err := Extract(
		context.Background(),
		fixtureZipPath(t, "simple.zip"),
		WithDestination(t.TempDir()),
		WithMaxFiles(2),
	)

	assert.Error(t, err)
	assert.ErrorContains(t, err, "file count limit exceeded")
}

func TestExtractMaxTotalSizeLimit(t *testing.T) {

	err := Extract(
		context.Background(),
		fixtureZipPath(t, "simple.zip"),
		WithDestination(t.TempDir()),
		WithMaxTotalSize(22),
	)

	assert.Error(t, err)
	assert.ErrorContains(t, err, "total size limit exceeded")
}

func TestExtractReturnsErrorForMissingZip(t *testing.T) {

	missingZipPath := filepath.Join(t.TempDir(), "missing.zip")
	err := Extract(context.Background(), missingZipPath, WithDestination(t.TempDir()))

	assert.Error(t, err)
	assert.ErrorContains(t, err, "stat zip file")
}

func TestExtractReturnsErrorForNonRegularPath(t *testing.T) {

	err := Extract(context.Background(), t.TempDir(), WithDestination(t.TempDir()))

	assert.Error(t, err)
	assert.ErrorContains(t, err, "zip path is not a regular file")
}

func TestExtractRespectsCanceledContext(t *testing.T) {

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := Extract(ctx, fixtureZipPath(t, "simple.zip"), WithDestination(t.TempDir()))

	assert.Error(t, err)
	assert.ErrorContains(t, err, "context canceled")
}

func TestExtractReaderHappyPath(t *testing.T) {

	zipBytes, err := os.ReadFile(fixtureZipPath(t, "simple.zip"))
	assert.NoError(t, err)

	destination := t.TempDir()
	err = ExtractReader(
		context.Background(),
		bytes.NewReader(zipBytes),
		int64(len(zipBytes)),
		WithDestination(destination),
	)

	assert.NoError(t, err)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file.txt"), expectedFixtureContent)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file 2.txt"), expectedFixtureContent)
	assertExtractedFileContent(t, filepath.Join(destination, "simple_file 3.txt"), expectedFixtureContent)
}

func TestExtractReaderRequiresDestination(t *testing.T) {

	zipBytes, err := os.ReadFile(fixtureZipPath(t, "simple.zip"))
	assert.NoError(t, err)

	err = ExtractReader(context.Background(), bytes.NewReader(zipBytes), int64(len(zipBytes)))

	assert.Error(t, err)
	assert.ErrorContains(t, err, "destination is required in reader mode")
}

func TestExtractReaderCreateDirNotSupported(t *testing.T) {

	zipBytes, err := os.ReadFile(fixtureZipPath(t, "simple.zip"))
	assert.NoError(t, err)

	err = ExtractReader(
		context.Background(),
		bytes.NewReader(zipBytes),
		int64(len(zipBytes)),
		WithDestination(t.TempDir()),
		WithCreateDir(),
	)

	assert.Error(t, err)
	assert.ErrorContains(t, err, "WithCreateDir is not supported in reader mode")
}

func fixtureZipPath(t *testing.T, fileName string) string {
	t.Helper()

	path := filepath.Join("testdata", fileName)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("zip fixture not found at %q: %v", path, err)
	}

	return path
}

func assertExtractedFileContent(t *testing.T, path string, expected string) {
	t.Helper()

	content, err := os.ReadFile(path)
	assert.NoError(t, err)
	assert.Equal(t, expected, string(content))
}

func assertPathDoesNotExist(t *testing.T, path string) {
	t.Helper()

	_, err := os.Stat(path)
	assert.Error(t, err)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func assertPathIsDir(t *testing.T, path string) {
	t.Helper()

	info, err := os.Stat(path)
	assert.NoError(t, err)
	if info != nil {
		assert.True(t, info.IsDir())
	}
}
