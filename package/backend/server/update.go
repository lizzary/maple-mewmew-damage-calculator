package server

import (
	"context"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"

	"maple/combat"
	"maple/update"
)

// NewWithUpdates enables the self-update endpoints for a locally hosted app.
// shutdown asks the HTTP server to drain requests after installer handoff.
func NewWithUpdates(registry combat.Registry, frontend fs.FS, version, executable string, shutdown func()) http.Handler {
	return newLocal(registry, frontend, &localUpdates{
		version: version,
		check: func(ctx context.Context) (update.Release, error) {
			return update.Check(ctx, version)
		},
		install: func(ctx context.Context, release update.Release) error {
			return release.Install(ctx, executable)
		},
		shutdown: shutdown,
	})
}

type localUpdates struct {
	version  string
	check    func(context.Context) (update.Release, error)
	install  func(context.Context, update.Release) error
	shutdown func()
	busy     atomic.Bool
}

func registerUpdates(mux *http.ServeMux, u *localUpdates, apiOnly bool) {
	if u != nil {
		// The page polls this while an installed update restarts the server; unlike
		// the check it never contacts GitHub.
		mux.HandleFunc("GET /api/version", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			writeJSON(w, http.StatusOK, map[string]string{"version": u.version})
		})
		mux.HandleFunc("/api/version", methodOnly("GET, HEAD"))
	}
	for path, method := range map[string]string{"/api/update/check": "GET", "/api/update": "POST"} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			if apiOnly {
				writeError(w, http.StatusForbidden, "服务端模式禁止程序更新")
				return
			}
			if r.Method != method {
				methodOnly(method)(w, r)
				return
			}
			if !localUpdateRequest(r) {
				writeError(w, http.StatusForbidden, "请从本机打开计算器进行更新")
				return
			}
			if u == nil {
				writeError(w, http.StatusServiceUnavailable, "此服务没有配置更新程序")
				return
			}
			u.handle(w, r)
		})
	}
}

func isLoopbackHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	return strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
}

func localUpdateRequest(r *http.Request) bool {
	// Both peer and Host matter when a local instance also listens on a LAN
	// interface or a browser resolves a third-party hostname to loopback.
	if !isLoopbackHost(r.RemoteAddr) || !isLoopbackHost(r.Host) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return false
	}
	if raw := r.Header.Get("Origin"); raw != "" {
		origin, err := url.Parse(raw)
		return err == nil && (origin.Scheme == "http" || origin.Scheme == "https") && isLoopbackHost(origin.Host)
	}
	return true
}

func (u *localUpdates) handle(w http.ResponseWriter, r *http.Request) {
	install := r.Method == http.MethodPost
	handedOff := false
	if install {
		if !u.busy.CompareAndSwap(false, true) {
			writeError(w, http.StatusConflict, "更新正在进行")
			return
		}
		defer func() {
			if !handedOff {
				u.busy.Store(false)
			}
		}()
	}
	release, err := u.check(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	if !install || !release.UpdateAvailable {
		writeJSON(w, http.StatusOK, release)
		return
	}
	if err := u.install(r.Context(), release); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	handedOff = true
	writeJSON(w, http.StatusAccepted, release)
	u.shutdown()
}
