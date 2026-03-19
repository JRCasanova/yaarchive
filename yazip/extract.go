package yazip

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// Extract extracts files from a zip archive path to a destination directory.
func Extract(ctx context.Context, zipPath string, opts ...Option) error {
	cfg := applyOptions(opts)

	if cfg.logger == nil {
		cfg.logger = slog.Default()
	}
	if ctx == nil {
		ctx = context.Background()
	}

	fileInfo, err := os.Stat(zipPath)
	if err != nil {
		return fmt.Errorf("yazip: stat zip file %q: %w", zipPath, err)
	}
	if !fileInfo.Mode().IsRegular() {
		return fmt.Errorf("yazip: zip path is not a regular file: %q", zipPath)
	}

	destDir := cfg.destination
	if destDir == "" {
		destDir = filepath.Dir(zipPath)
	}
	if cfg.createDir {
		base := strings.TrimSuffix(filepath.Base(zipPath), filepath.Ext(zipPath))
		destDir = filepath.Join(destDir, base)
	}

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("yazip: could not create destination directory %q: %w", destDir, err)
	}

	cfg.logger.Info("extraction started", "zip", zipPath, "destination", destDir)

	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("yazip: open zip file %q: %w", zipPath, err)
	}
	defer func() { _ = reader.Close() }()

	if err := extractFiles(ctx, reader.File, destDir, cfg); err != nil {
		return err
	}

	return nil
}

// ExtractReader extracts files from an in-memory or streamed zip archive.
func ExtractReader(ctx context.Context, r io.ReaderAt, size int64, opts ...Option) error {
	cfg := applyOptions(opts)

	if cfg.logger == nil {
		cfg.logger = slog.Default()
	}

	if ctx == nil {
		ctx = context.Background()
	}

	if cfg.destination == "" {
		return fmt.Errorf("yazip: destination is required in reader mode")
	}
	if cfg.createDir {
		return fmt.Errorf("yazip: WithCreateDir is not supported in reader mode")
	}

	if err := os.MkdirAll(cfg.destination, 0o755); err != nil {
		return fmt.Errorf("yazip: create destination directory %q: %w", cfg.destination, err)
	}

	cfg.logger.Info("extraction started", "source", "reader", "destination", cfg.destination)

	reader, err := zip.NewReader(r, size)
	if err != nil {
		return fmt.Errorf("yazip: open zip reader: %w", err)
	}

	if err := extractFiles(ctx, reader.File, cfg.destination, cfg); err != nil {
		return err
	}

	return nil
}

// extractFiles performs the extraction loop for zip entries.
func extractFiles(ctx context.Context, files []*zip.File, destDir string, opts *options) error {

	var extractedCount int
	var processedCount int
	var totalBytes int64

	for _, entry := range files {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("yazip: context canceled: %w", err)
		}

		processedCount++
		if err := checkFileCount(processedCount, opts.maxFiles); err != nil {
			return fmt.Errorf("yazip: check max files: %w", err)
		}

		entryPath := normalizeEntryPath(entry.Name)
		if !shouldExtract(entryPath, entry.FileInfo(), opts) {
			opts.logger.Debug("entry skipped", "entry", entry.Name, "reason", "filtered")
			continue
		}

		resolvedPath, err := validatePath(destDir, entryPath)
		if err != nil {
			return fmt.Errorf("yazip: validate path for %q: %w", entry.Name, err)
		}

		entryInfo := entry.FileInfo()
		mode := resolvedMode(entryInfo, opts)
		if entryInfo.IsDir() {
			if !opts.flatten {
				if err := os.MkdirAll(resolvedPath, mode); err != nil {
					return fmt.Errorf("yazip: create directory %q: %w", resolvedPath, err)
				}
				opts.logger.Debug("directory created", "entry", entry.Name, "path", resolvedPath)
			}
			continue
		}

		if opts.flatten {
			resolvedPath, err = validatePath(destDir, filepath.Base(entryPath))
			if err != nil {
				return fmt.Errorf("yazip: validate path for %q: %w", entry.Name, err)
			}
		}

		if opts.overwrite != OverwriteAlways {
			stat, err := os.Stat(resolvedPath)
			if err == nil {
				switch opts.overwrite {
				case OverwriteNever:
					opts.logger.Warn("overwrite skipped", "entry", entry.Name, "path", resolvedPath, "reason", "destination exists")
					continue
				case OverwriteIfNewer:
					if !entry.Modified.After(stat.ModTime()) {
						opts.logger.Warn("overwrite skipped", "entry", entry.Name, "reason", "destination is newer or same age")
						continue
					}
				}
			} else if !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("yazip: stat destination %q: %w", resolvedPath, err)
			}
		}

		if err := checkTotalSize(totalBytes+int64(entry.UncompressedSize64), opts.maxTotalSize); err != nil {
			return fmt.Errorf("yazip: check total size: %w", err)
		}

		copied, err := extractSingleFile(entry, resolvedPath, mode)
		if err != nil {
			return err
		}

		totalBytes += copied

		extractedCount++
		opts.logger.Debug("file extracted", "entry", entry.Name, "path", resolvedPath, "bytes", copied)
	}

	opts.logger.Info("extraction complete", "files", extractedCount, "bytes", totalBytes, "destination", destDir)
	return nil
}

func resolvedMode(info fs.FileInfo, opts *options) fs.FileMode {
	if opts.mode != nil {
		return *opts.mode
	}
	if opts.preservePermissions {
		if mode := info.Mode().Perm(); mode != 0 {
			return mode
		}
	}
	if info.IsDir() {
		return 0o755
	}
	return 0o644
}

func extractSingleFile(entry *zip.File, resolvedPath string, mode fs.FileMode) (copied int64, err error) {
	src, err := entry.Open()
	if err != nil {
		return 0, fmt.Errorf("yazip: open zip entry %q: %w", entry.Name, err)
	}
	defer func() {
		if closeErr := src.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("yazip: close zip entry %q: %w", entry.Name, closeErr)
		}
	}()

	if err := os.MkdirAll(filepath.Dir(resolvedPath), mode); err != nil {
		return 0, fmt.Errorf("yazip: create parent directory for %q: %w", resolvedPath, err)
	}

	dst, err := os.OpenFile(resolvedPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return 0, fmt.Errorf("yazip: open destination file %q: %w", resolvedPath, err)
	}
	defer func() {
		if closeErr := dst.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("yazip: close destination file %q: %w", resolvedPath, closeErr)
		}
	}()

	if copied, err = io.Copy(dst, src); err != nil {
		return copied, fmt.Errorf("yazip: copy %q to %q: %w", entry.Name, resolvedPath, err)
	}

	return copied, nil
}
