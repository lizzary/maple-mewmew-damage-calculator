// Package tui is the server's terminal interface, built with Bubble Tea. Its home page
// shows Maple, the project's emblem, beside where the calculator is served and what it
// has been doing, over a live tail of the request log; a log page scrolls and pages back
// through the whole log, and a help page lists the commands. A command line at the bottom
// takes slash commands (/log, /open, /clear, /quit …) with a menu and completion; single
// keys on an empty line are shortcuts.
//
// The server keeps running on its own goroutines; it reports to the interface
// through a UI, whose methods never block a request.
package tui

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"
)

// Modes, as in config.toml.
const (
	ModeLocal = "local"
	ModeAPI   = "api"
)

// Info describes the running service.
type Info struct {
	Version  string
	Mode     string // ModeLocal or ModeAPI
	Addr     string // the address the server listens on
	Frontend string // local mode: directory of the hosted page
}

// Request is one finished HTTP request.
type Request struct {
	Time     time.Time
	Method   string
	Path     string
	Status   int
	Duration time.Duration
	Remote   string // client IP
}

// Supported reports whether the process runs in an interactive terminal that
// the interface can take over.
func Supported() bool {
	return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd()) && os.Getenv("TERM") != "dumb"
}

// UI connects the server to the interface. Events sent before Run are kept
// until it starts; when the interface falls behind, events are dropped
// rather than holding up requests.
type UI struct {
	info   Info
	events chan tea.Msg
}

func New(info Info) *UI {
	return &UI{info: info, events: make(chan tea.Msg, 4096)}
}

// Run takes over the terminal until the user quits or the server hands over
// to an update. An error means the terminal could not be used.
func (u *UI) Run() error {
	program := tea.NewProgram(newModel(u.info, asciiOnly(), openBrowser))
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case msg := <-u.events:
				program.Send(msg)
			case <-done:
				return
			}
		}
	}()
	_, err := program.Run()
	if errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	return err
}

// asciiOnly picks ASCII decorations. MAPLE_TUI_ASCII=1 or 0 overrides the
// detection of consoles that draw ambiguous-width characters double wide.
func asciiOnly() bool {
	switch os.Getenv("MAPLE_TUI_ASCII") {
	case "1", "true":
		return true
	case "0", "false":
		return false
	}
	return legacyConsole()
}

func (u *UI) send(msg tea.Msg) {
	select {
	case u.events <- msg:
	default:
	}
}

// Request adds a finished request to the log.
func (u *UI) Request(r Request) { u.send(requestMsg(r)) }

// Failed shows that the server could not start or stopped serving.
func (u *UI) Failed(err error) { u.send(failedMsg{err}) }

// Updating shows that an update took over; the interface then closes itself.
func (u *UI) Updating() { u.send(updatingMsg{}) }

// Log is a writer for the log package: each line becomes a log entry.
func (u *UI) Log() io.Writer { return &logWriter{ui: u} }

type logWriter struct {
	ui  *UI
	mu  sync.Mutex
	buf []byte
}

func (w *logWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			return len(p), nil
		}
		w.ui.send(logMsg{at: time.Now(), text: strings.TrimRight(string(w.buf[:i]), "\r")})
		w.buf = w.buf[i+1:]
	}
}

// Banner is the emblem and title for the plain log mode on a terminal.
func Banner(info Info) string {
	return banner(info, colorprofile.Detect(os.Stdout, os.Environ()), asciiOnly())
}

// banner leaves Maple out below 256 colours: a block picture without its
// colours is noise.
func banner(info Info, profile colorprofile.Profile, ascii bool) string {
	name := lipgloss.NewStyle().Foreground(newTheme(nil).accent).Bold(true).Render("枫糖喵喵")
	title := name + "  配队伤害计算器  " + info.Version
	if profile < colorprofile.ANSI256 {
		return title
	}
	a := newArt(artSource)
	lines := a.emblem(sizeMedium, ascii).lines(a.pic.colors, false)
	return strings.Join(append(lines, "", title), "\n")
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
