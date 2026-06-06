//go:build !windows

package cli

// enableVirtualTerminal is a no-op on non-Windows platforms, where terminals
// interpret ANSI escape sequences natively. It returns true so colour stays on.
func enableVirtualTerminal() bool { return true }
