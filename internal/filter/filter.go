package filter

import (
	"path/filepath"
	"strings"
)

type Filter struct {
	ignoredDirs  []string
	ignoredExts  []string
	ignoredNames []string
	ignoredPfx   []string
	ignoredSfx   []string
}

func New(extraIgnoreDirs []string) *Filter {

	dirs := []string{
		".git",
		"node_modules",
		".idea",
		".vscode",
		"vendor",
		"bin",
		"dist",
		"build",
		"out",
		".cache",
		"__pycache__",
		".hg",
		".svn",
	}

	dirs = append(dirs, extraIgnoreDirs...)

	return &Filter{
		ignoredDirs: dirs,

		ignoredExts: []string{
			".swp", ".swo",
			".tmp", ".temp",
			".log",
			".bak",
			".orig",
			".pyc",
			".class",
			".o", ".a",
			".test",
		},

		ignoredNames: []string{
			".DS_Store",
			"Thumbs.db",
			".gitignore",
			".gitkeep",
		},

		ignoredPfx: []string{
			".#",
			"#",
			"~",
		},

		ignoredSfx: []string{
			"~",
			".swp",
		},
	}
}

func (f *Filter) ShouldIgnorePath(path string) bool {

	normalized := filepath.ToSlash(path)
	parts := strings.Split(normalized, "/")

	for _, part := range parts {

		if part == "" {
			continue
		}

		for _, ignored := range f.ignoredDirs {
			if strings.EqualFold(part, ignored) {
				return true
			}
		}
	}

	base := filepath.Base(path)

	// Ignore Go test files.
	// The hotreload tool focuses on rebuilding the application binary.
	// During TDD this behavior may be undesirable, so this could
	// be made configurable in the future (e.g. --include-tests).
	if strings.HasSuffix(base, "_test.go") {
		return true
	}

	// Ignore docs/config directories
	if strings.Contains(normalized, "/docs/") ||
		strings.Contains(normalized, "/configs/") {
		return true
	}

	for _, name := range f.ignoredNames {
		if strings.EqualFold(base, name) {
			return true
		}
	}

	for _, pfx := range f.ignoredPfx {
		if strings.HasPrefix(base, pfx) {
			return true
		}
	}

	for _, sfx := range f.ignoredSfx {
		if strings.HasSuffix(base, sfx) {
			return true
		}
	}

	ext := strings.ToLower(filepath.Ext(base))

	for _, ignored := range f.ignoredExts {
		if ext == ignored {
			return true
		}
	}

	// Only rebuild for Go files or modules
	if ext != ".go" &&
		base != "go.mod" &&
		base != "go.sum" {
		return true
	}

	return false
}

func (f *Filter) ShouldIgnoreDir(dir string) bool {

	base := filepath.Base(dir)

	for _, ignored := range f.ignoredDirs {
		if strings.EqualFold(base, ignored) {
			return true
		}
	}

	normalized := filepath.ToSlash(dir)
	parts := strings.Split(normalized, "/")

	for _, part := range parts {

		if part == "" {
			continue
		}

		for _, ignored := range f.ignoredDirs {
			if strings.EqualFold(part, ignored) {
				return true
			}
		}
	}

	return false
}
