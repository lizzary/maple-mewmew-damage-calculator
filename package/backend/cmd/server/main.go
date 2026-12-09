package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"

	"maple/catalog"
	"maple/server"
	"maple/tui"
	"maple/update"
)

// Release builds set this to the GitHub release tag with -ldflags.
var version = "0.0.0-dev"

func main() {
	if update.RunInstaller() {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	dir := filepath.Dir(exe)
	cfg, err := loadConfig("config.toml")
	if err != nil {
		log.Fatal(err)
	}
	flag.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP 监听地址")
	frontend := flag.String("frontend", filepath.Join(dir, "frontend"), "本地托管模式的前端构建目录")
	noTUI := flag.Bool("no_tui", false, "不使用终端界面，直接在终端输出日志")
	flag.Parse()

	s := newService(cfg, *frontend, exe)
	if !*noTUI && tui.Supported() && s.runTUI() {
		if s.listen != nil || s.serveErr != nil {
			os.Exit(1)
		}
		return
	}
	s.runPlain()
}

// service is the HTTP server, shared by the terminal interface and the plain
// log mode: if the interface cannot take the terminal, the same server keeps
// running and its log goes to the terminal instead.
type service struct {
	cfg      config
	frontend string
	info     tui.Info
	server   *http.Server
	listener net.Listener
	listen   error // why the address could not be opened

	restart   chan struct{} // closed once an update's installer has taken over
	serveOnce sync.Once
	served    chan struct{} // closed when Serve returns
	serveErr  error
	record    atomic.Pointer[func(server.Access)]
}

func newService(cfg config, frontend, exe string) *service {
	s := &service{cfg: cfg, frontend: frontend, restart: make(chan struct{}), served: make(chan struct{})}
	s.info = tui.Info{Version: version, Mode: cfg.Mode, Addr: cfg.Addr}
	registry := catalog.Default()
	var handler http.Handler
	if cfg.Mode == modeAPI {
		handler = server.NewAPI(registry)
	} else {
		s.info.Frontend = frontend
		var once sync.Once
		handler = server.NewWithUpdates(registry, os.DirFS(frontend), version, exe, func() { once.Do(func() { close(s.restart) }) })
	}
	s.setRecorder(func(server.Access) {})
	handler = server.LogRequests(handler, func(a server.Access) { (*s.record.Load())(a) })
	s.server = &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	// Open the address first, so a busy port is reported before anything else.
	s.listener, s.listen = net.Listen("tcp", cfg.Addr)
	if s.listen == nil {
		s.info.Addr = s.listener.Addr().String()
	}
	return s
}

func (s *service) setRecorder(record func(server.Access)) { s.record.Store(&record) }

// serve starts answering requests once, whichever mode asks first.
func (s *service) serve() {
	s.serveOnce.Do(func() {
		if s.cfg.Mode == modeAPI {
			log.Printf("API 模式，监听 %s", s.info.Addr)
		} else {
			log.Printf("本地托管模式，监听 %s，前端目录 %s", s.info.Addr, s.frontend)
			if _, err := os.Stat(filepath.Join(s.frontend, "index.html")); err != nil {
				log.Printf("没有找到前端页面 %s：请把前端构建放进程序旁的 frontend 目录，或用 -frontend 指定", filepath.Join(s.frontend, "index.html"))
			}
		}
		go func() {
			if err := s.server.Serve(s.listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
				s.serveErr = err
			}
			close(s.served)
		}()
	})
}

// stop lets requests in progress finish, then closes the server.
func (s *service) stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.server.Shutdown(ctx); err != nil {
		log.Printf("等待请求结束：%v", err)
	}
}

// runTUI shows the interface until the user quits or an update takes over.
// False means the terminal could not be used and nothing was stopped.
func (s *service) runTUI() bool {
	ui := tui.New(s.info)
	s.setRecorder(func(a server.Access) { ui.Request(tui.Request(a)) })
	out, flags := log.Writer(), log.Flags()
	log.SetOutput(ui.Log())
	log.SetFlags(0)
	if s.listen != nil {
		ui.Failed(s.listen)
	} else {
		s.serve()
	}
	go func() {
		select {
		case <-s.restart:
			ui.Updating()
		case <-s.served:
			if s.serveErr != nil {
				ui.Failed(s.serveErr)
			}
		}
	}()
	err := ui.Run()
	log.SetOutput(out)
	log.SetFlags(flags)
	if err != nil {
		log.Printf("无法使用终端界面（%v），改为直接输出日志", err)
		return false
	}
	if s.listen == nil {
		s.stop()
	}
	return true
}

// runPlain writes the log to the terminal and stops on Ctrl+C or an update.
func (s *service) runPlain() {
	if term.IsTerminal(os.Stdout.Fd()) {
		lipgloss.Println(tui.Banner(s.info) + "\n")
	}
	s.setRecorder(func(a server.Access) {
		log.Printf("%-7s %d %8s  %s  %s", a.Method, a.Status, took(a.Duration), a.Path, a.Remote)
	})
	if s.listen != nil {
		log.Fatal(s.listen)
	}
	s.serve()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	select {
	case <-s.served:
		if s.serveErr != nil {
			log.Fatal(s.serveErr)
		}
		return
	case <-s.restart:
		log.Print("更新程序已接手，服务退出后会自动重启")
	case <-ctx.Done():
		log.Print("正在停止服务")
	}
	s.stop()
}

func took(d time.Duration) string {
	if d < time.Millisecond {
		return "<1ms"
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d/time.Millisecond)
	}
	return fmt.Sprintf("%.1fs", d.Seconds())
}
