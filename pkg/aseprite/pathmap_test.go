package aseprite

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

func TestIdentityMapperReturnsPathUnchanged(t *testing.T) {
	m := IdentityMapper{}
	got, err := m.ToAseprite("/tmp/pixel-mcp/sprite.aseprite")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "/tmp/pixel-mcp/sprite.aseprite" {
		t.Errorf("got %q, want unchanged path", got)
	}
}

func TestIsWindowsPath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{"drive letter backslash", `C:\Users\vized\sprite.aseprite`, true},
		{"drive letter forward slash", `C:/Users/vized/sprite.aseprite`, true},
		{"UNC path", `\\wsl.localhost\Debian\tmp\foo`, true},
		{"linux absolute", "/tmp/pixel-mcp/foo.aseprite", false},
		{"linux mnt path", "/mnt/c/Users/vized/foo.png", false},
		{"relative", "foo.aseprite", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isWindowsPath(tt.path); got != tt.want {
				t.Errorf("isWindowsPath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestWSLPathMapperPassesThroughWindowsPaths(t *testing.T) {
	m := WSLPathMapper{}
	got, err := m.ToAseprite(`C:\Users\vized\sprite.aseprite`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != `C:\Users\vized\sprite.aseprite` {
		t.Errorf("windows path should pass through, got %q", got)
	}
}

func TestWSLPathMapperTranslatesLinuxPaths(t *testing.T) {
	if _, err := exec.LookPath("wslpath"); err != nil {
		t.Skip("wslpath not available")
	}
	m := WSLPathMapper{}
	got, err := m.ToAseprite("/tmp/pixel-mcp-test-path/foo.aseprite")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(got, `\`) {
		t.Errorf("expected Windows-form path, got %q", got)
	}
}

func TestDetectPathMapper(t *testing.T) {
	wslAvailable := false
	if _, err := exec.LookPath("wslpath"); err == nil {
		wslAvailable = true
	}

	t.Run("non-exe path yields identity", func(t *testing.T) {
		if _, ok := DetectPathMapper("/usr/bin/aseprite").(IdentityMapper); !ok {
			t.Error("expected IdentityMapper for non-exe path")
		}
	})

	t.Run("exe path yields WSL mapper when on linux with wslpath", func(t *testing.T) {
		m := DetectPathMapper("/mnt/c/Program Files/Aseprite/Aseprite.exe")
		_, isWSL := m.(WSLPathMapper)
		wantWSL := runtime.GOOS == "linux" && wslAvailable
		if isWSL != wantWSL {
			t.Errorf("got WSLPathMapper=%v, want %v (GOOS=%s wslpath=%v)", isWSL, wantWSL, runtime.GOOS, wslAvailable)
		}
	})

	t.Run("exe suffix is case-insensitive", func(t *testing.T) {
		m := DetectPathMapper("/mnt/c/Aseprite/ASEPRITE.EXE")
		_, isWSL := m.(WSLPathMapper)
		wantWSL := runtime.GOOS == "linux" && wslAvailable
		if isWSL != wantWSL {
			t.Errorf("got WSLPathMapper=%v, want %v", isWSL, wantWSL)
		}
	})
}
