//go:build !windows

package tui

// legacyConsole: terminals elsewhere draw box-drawing characters one cell wide.
func legacyConsole() bool { return false }
