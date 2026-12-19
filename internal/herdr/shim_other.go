//go:build !windows

package herdr

// resolveShim: scoop's shims are on Windows only.
func resolveShim(name string) string { return name }
