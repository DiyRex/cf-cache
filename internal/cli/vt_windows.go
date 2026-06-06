//go:build windows

package cli

import (
	"syscall"
	"unsafe"
)

// enableVirtualTerminalProcessing is the Windows console flag that makes the
// console interpret ANSI/VT escape sequences (Windows 10 1511+).
const enableVirtualTerminalProcessing = 0x0004

// enableVirtualTerminal turns on VT processing for stdout so our ANSI colour
// codes render. It uses kernel32 directly to stay dependency-free and returns
// false (colour disabled) if the console can't be put into VT mode.
func enableVirtualTerminal() bool {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getConsoleMode := kernel32.NewProc("GetConsoleMode")
	setConsoleMode := kernel32.NewProc("SetConsoleMode")

	handle, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil {
		return false
	}

	var mode uint32
	if r, _, _ := getConsoleMode.Call(uintptr(handle), uintptr(unsafe.Pointer(&mode))); r == 0 {
		return false
	}
	if mode&enableVirtualTerminalProcessing != 0 {
		return true
	}
	r, _, _ := setConsoleMode.Call(uintptr(handle), uintptr(mode|enableVirtualTerminalProcessing))
	return r != 0
}
