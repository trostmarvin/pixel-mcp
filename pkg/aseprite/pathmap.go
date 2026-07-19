package aseprite

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// PathMapper translates filesystem paths from the server's host form into
// the form the Aseprite process understands. The default identity mapping
// applies when the server and Aseprite share the same filesystem view; a
// translating mapper is needed when they do not, such as a Linux server
// inside WSL2 driving a Windows Aseprite executable.
//
// Implementations must be safe for concurrent use.
type PathMapper interface {
	// ToAseprite returns the path as the Aseprite process must see it.
	ToAseprite(path string) (string, error)
}

// IdentityMapper returns paths unchanged. It is the default mapper when the
// server and Aseprite share the same filesystem view.
type IdentityMapper struct{}

// ToAseprite returns the path unchanged.
func (IdentityMapper) ToAseprite(path string) (string, error) { return path, nil }

// WSLPathMapper translates Linux paths to Windows form via the wslpath
// utility, for a Linux (WSL2) server driving a Windows Aseprite executable.
// Paths already in Windows form pass through unchanged.
type WSLPathMapper struct{}

// ToAseprite converts a Linux path to its Windows form (e.g. /tmp/x becomes
// \\wsl.localhost\<distro>\tmp\x and /mnt/c/y becomes C:\y).
func (WSLPathMapper) ToAseprite(path string) (string, error) {
	if isWindowsPath(path) {
		return path, nil
	}
	out, err := exec.Command("wslpath", "-w", path).Output()
	if err != nil {
		return "", fmt.Errorf("wslpath -w %q failed: %w", path, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// isWindowsPath reports whether p is already in Windows form: a drive-letter
// path (C:\ or C:/) or a UNC path (\\server\share).
func isWindowsPath(p string) bool {
	if strings.HasPrefix(p, `\\`) {
		return true
	}
	if len(p) >= 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/') {
		c := p[0]
		return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
	}
	return false
}

// DetectPathMapper selects the mapper for the given Aseprite executable
// path. It returns WSLPathMapper when running on Linux with a Windows .exe
// target and wslpath available (the WSL2 interop scenario), and
// IdentityMapper otherwise. Detection uses only the configured path — no
// environment variables or discovery.
func DetectPathMapper(execPath string) PathMapper {
	if runtime.GOOS == "linux" && strings.HasSuffix(strings.ToLower(execPath), ".exe") {
		if _, err := exec.LookPath("wslpath"); err == nil {
			return WSLPathMapper{}
		}
	}
	return IdentityMapper{}
}
