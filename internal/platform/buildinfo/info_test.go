package buildinfo

import (
	"runtime"
	"testing"
)

func TestCurrent(t *testing.T) {
	info := Current()

	if info.Version != Version {
		t.Fatal("incorrect version")
	}

	if info.Commit != Commit {
		t.Fatal("incorrect commit")
	}

	if info.OS != runtime.GOOS {
		t.Fatal("incorrect operating system")
	}

	if info.Arch != runtime.GOARCH {
		t.Fatal("incorrect architecture")
	}

	if info.GoVersion == "" {
		t.Fatal("missing Go version")
	}
}
