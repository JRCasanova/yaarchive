// Package yazip provides a high-level, ergonomic API for extracting zip
// archives. It wraps Go's archive/zip standard library with a functional
// options pattern that enables common operations, such as filtering files,
// controlling destination directories, and enforcing security limits, without
// requiring boilerplate code.
//
// # Basic Usage
//
//	err := yazip.Extract(ctx, "archive.zip")
//
// # With Options
//
//	err := yazip.Extract(ctx, "archive.zip",
//	    yazip.WithDestination("/tmp/output"),
//	    yazip.WithCreateDir(),
//	    yazip.WithIgnorePrefix("__MACOSX", "."),
//	    yazip.WithMaxTotalSize(500*1024*1024),
//	)
//
// # Security
//
// Zip-slip protection is always enabled and cannot be disabled. Archive entries
// that would resolve outside the destination directory cause an immediate error.
//
// Size and count limits can be set via [WithMaxTotalSize] and [WithMaxFiles]
// to protect against zip bombs.
package yazip

import (
	"io/fs"
	"log/slog"
)

// OverwriteMode controls behavior when a destination file already exists.
type OverwriteMode int

const (
	// OverwriteAlways overwrites destination files when they already exist.
	OverwriteAlways OverwriteMode = iota
	// OverwriteNever keeps destination files unchanged when they already exist.
	OverwriteNever
	// OverwriteIfNewer overwrites destination files only when the archive entry
	// has a newer modification time than the destination file.
	OverwriteIfNewer
)

// Option configures extraction behavior. Use the With* functions to create options.
type Option func(*options)

// options is the internal configuration struct populated by Option functions.
type options struct {
	destination         string
	createDir           bool
	ignore              map[string]bool
	only                map[string]bool
	ignorePrefixes      []string
	ignoreRegexes       []string
	onlyRegexes         []string
	filterFn            func(string, fs.FileInfo) bool
	flatten             bool
	overwrite           OverwriteMode
	maxTotalSize        int64
	maxFiles            int
	preservePermissions bool
	mode                *fs.FileMode
	logger              *slog.Logger
}

// defaultOptions returns the default extraction configuration.
func defaultOptions() options {
	return options{
		destination: "",
		createDir:   false,
		ignore:      make(map[string]bool),
		only:        make(map[string]bool),
		overwrite:   OverwriteAlways,
		logger:      nil,
	}
}

// applyOptions applies user-provided options on top of the defaults.
func applyOptions(opts []Option) *options {
	cfg := defaultOptions()

	for _, opt := range opts {
		if opt == nil {
			continue
		}

		opt(&cfg)
	}
	return &cfg
}

// WithDestination sets the extraction target directory.
func WithDestination(dir string) Option {
	return func(o *options) {
		o.destination = dir
	}
}

// WithCreateDir creates a directory named after the zip file inside the destination.
func WithCreateDir() Option {
	return func(o *options) {
		o.createDir = true
	}
}

// WithIgnore adds exact relative paths to the ignore set.
func WithIgnore(paths ...string) Option {
	return func(o *options) {
		if o.ignore == nil {
			o.ignore = make(map[string]bool)
		}
		for _, path := range paths {
			normalized := normalizeEntryPath(path)
			if normalized == "" {
				continue
			}
			o.ignore[normalized] = true
		}
	}
}

// WithOnly adds exact relative paths to the allowlist.
func WithOnly(paths ...string) Option {
	return func(o *options) {
		if o.only == nil {
			o.only = make(map[string]bool)
		}
		for _, path := range paths {
			normalized := normalizeEntryPath(path)
			if normalized == "" {
				continue
			}
			o.only[normalized] = true
		}
	}
}

// WithIgnorePrefix skips entries whose name starts with any provided prefix.
// Prefixes are matched against the last element of the relative entry path
func WithIgnorePrefix(prefixes ...string) Option {
	return func(o *options) {
		for _, prefix := range prefixes {
			if prefix == "" {
				continue
			}
			o.ignorePrefixes = append(o.ignorePrefixes, prefix)
		}
	}
}

// WithIgnoreRegex skips entries matching any provided regex pattern.
func WithIgnoreRegex(patterns ...string) Option {
	return func(o *options) {
		for _, pattern := range patterns {
			if pattern == "" {
				continue
			}
			o.ignoreRegexes = append(o.ignoreRegexes, pattern)
		}
	}
}

// WithOnlyRegex extracts only entries matching at least one provided regex pattern.
func WithOnlyRegex(patterns ...string) Option {
	return func(o *options) {
		for _, pattern := range patterns {
			if pattern == "" {
				continue
			}
			o.onlyRegexes = append(o.onlyRegexes, pattern)
		}
	}
}

// WithFilter sets a custom per-entry filter function.
func WithFilter(fn func(string, fs.FileInfo) bool) Option {
	return func(o *options) {
		o.filterFn = fn
	}
}

// WithFlatten discards directory structure and extracts all files into destination root.
func WithFlatten() Option {
	return func(o *options) {
		o.flatten = true
	}
}

// WithOverwrite sets the overwrite policy.
func WithOverwrite(mode OverwriteMode) Option {
	return func(o *options) {
		o.overwrite = mode
	}
}

// WithMaxTotalSize limits cumulative extracted bytes across all files.
func WithMaxTotalSize(n int64) Option {
	return func(o *options) {
		if n < 0 {
			n = 0
		}
		o.maxTotalSize = n
	}
}

// WithMaxFiles limits the number of files processed from the archive.
func WithMaxFiles(n int) Option {
	return func(o *options) {
		if n < 0 {
			n = 0
		}
		o.maxFiles = n
	}
}

// WithPreservePermissions uses permissions stored in the archive when available.
func WithPreservePermissions() Option {
	return func(o *options) {
		o.preservePermissions = true
	}
}

// WithMode overrides permissions for all extracted files and created directories.
func WithMode(mode fs.FileMode) Option {
	return func(o *options) {
		o.mode = &mode
	}
}

// WithLogger sets a custom structured logger for extraction.
func WithLogger(logger *slog.Logger) Option {
	return func(o *options) {
		o.logger = logger
	}
}
