//go:build windows

package tui

import (
	"os"

	"golang.org/x/sys/windows"
)

// legacyConsole reports a classic console host on an East Asian code page. Its
// CJK fonts draw box-drawing and other "ambiguous" characters two cells wide,
// which would break the frame, so the interface sticks to ASCII there.
// Windows Terminal sets WT_SESSION and draws them one cell wide.
func legacyConsole() bool {
	if os.Getenv("WT_SESSION") != "" {
		return false
	}
	cp, err := windows.GetConsoleOutputCP()
	if err != nil {
		return false
	}
	switch cp {
	case 932, 936, 949, 950, 54936: // Japanese, Simplified Chinese, Korean, Traditional Chinese, GB 18030
		return true
	}
	return false
}
