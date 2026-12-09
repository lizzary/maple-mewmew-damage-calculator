//go:build !windows

package update

import "syscall"

// ownConsole keeps the default: the restarted server inherits nothing.
func ownConsole() *syscall.SysProcAttr { return nil }
