//go:build windows

package update

import (
	"syscall"

	"golang.org/x/sys/windows"
)

// ownConsole opens the restarted server in a console window of its own. The
// installer runs hidden, and a console it passed on would hide the server too.
func ownConsole() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_CONSOLE}
}
