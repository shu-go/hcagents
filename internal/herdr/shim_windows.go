//go:build windows

package herdr

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// resolveShim returns the real exe behind a scoop shim (hc.exe with an hc.shim
// beside it), so that killing the command kills the program itself and not just
// the shim. Anything else is returned as it is.
func resolveShim(name string) string {
	exe, err := exec.LookPath(name)
	if err != nil {
		return name
	}
	b, err := os.ReadFile(strings.TrimSuffix(exe, filepath.Ext(exe)) + ".shim")
	if err != nil {
		return name
	}
	target := ""
	for line := range strings.Lines(string(b)) {
		k, v, _ := strings.Cut(line, "=")
		v = strings.Trim(strings.TrimSpace(v), `"`)
		switch strings.TrimSpace(k) {
		case "path":
			target = v
		case "args":
			if v != "" {
				return name // leave the extra arguments to the shim
			}
		}
	}
	if !strings.EqualFold(filepath.Ext(target), ".exe") {
		return name
	}
	if _, err := os.Stat(target); err != nil {
		return name
	}
	return target
}
