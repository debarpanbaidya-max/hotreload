package filter

import (
	"testing"
)

func TestShouldIgnorePath(t *testing.T) {
	f := New(nil)

	cases := []struct {
		path   string
		ignore bool
	}{
		{"main.go", false},
		{"internal/watcher/watcher.go", false},
		{".git/config", true},
		{".git/HEAD", true},
		{"node_modules/pkg/index.js", true},
		{"bin/server", true},
		{"bin/server.exe", true},
		{"vendor/github.com/foo/bar.go", true},
		{"file.swp", true},
		{"file.tmp", true},
		{".#main.go", true},         // emacs lock
		{"#main.go#", false},        // not matching our prefix pattern (# at end is suffix ~)
		{"main.go~", true},          // vim backup
		{".DS_Store", true},
		{"go.mod", false},
		{"go.sum", false},
		{"internal/.git/config", true},
	}

	for _, c := range cases {
		got := f.ShouldIgnorePath(c.path)
		if got != c.ignore {
			t.Errorf("ShouldIgnorePath(%q) = %v, want %v", c.path, got, c.ignore)
		}
	}
}

func TestShouldIgnoreDir(t *testing.T) {
	f := New(nil)

	cases := []struct {
		dir    string
		ignore bool
	}{
		{".git", true},
		{"node_modules", true},
		{"bin", true},
		{"internal", false},
		{"cmd", false},
		{"vendor", true},
		{"internal/watcher", false},
	}

	for _, c := range cases {
		got := f.ShouldIgnoreDir(c.dir)
		if got != c.ignore {
			t.Errorf("ShouldIgnoreDir(%q) = %v, want %v", c.dir, got, c.ignore)
		}
	}
}

func TestExtraIgnoreDirs(t *testing.T) {
	f := New([]string{"myprivatedir"})

	if !f.ShouldIgnoreDir("myprivatedir") {
		t.Error("expected myprivatedir to be ignored")
	}
	if f.ShouldIgnoreDir("internal") {
		t.Error("expected internal to not be ignored")
	}
}
