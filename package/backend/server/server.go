// Package server exposes the catalog and timeline and serves a built React app.
package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"maple/combat"
	"maple/timeline"
)

const maxRequestBytes = 1 << 20

func New(registry combat.Registry, frontend fs.FS) http.Handler {
	return newLocal(registry, frontend, nil)
}

func newLocal(registry combat.Registry, frontend fs.FS, updates *localUpdates) http.Handler {
	mux := apiMux(registry, false)
	registerUpdates(mux, updates, false)
	mux.Handle("/", static(frontend))
	return mux
}

// NewAPI serves the calculator API to separately hosted browser clients.
func NewAPI(registry combat.Registry) http.Handler {
	mux := apiMux(registry, true)
	registerUpdates(mux, nil, true)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		mux.ServeHTTP(w, r)
	})
}

func apiMux(registry combat.Registry, crossOrigin bool) *http.ServeMux {
	mux := http.NewServeMux()
	catalog := newCatalogBody(registry)
	mux.HandleFunc("GET /api/catalog", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, catalog)
	})
	mux.HandleFunc("POST /api/simulate", func(w http.ResponseWriter, r *http.Request) {
		var req timeline.Request
		if !decode(w, r, &req) {
			return
		}
		result, err := timeline.Run(registry, req)
		if err != nil {
			writeRunError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
	// Probe checks an edited sequence and lists the inputs available at its cursor.
	mux.HandleFunc("POST /api/probe", func(w http.ResponseWriter, r *http.Request) {
		var req timeline.ProbeRequest
		if !decode(w, r, &req) {
			return
		}
		result, err := timeline.Probe(registry, req)
		if err != nil {
			writeRunError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
	// Register the known paths explicitly to retain their Allow header even
	// though other /api paths have a catch-all JSON 404 handler.
	for path, methods := range map[string]string{
		"/api/catalog":  "GET, HEAD",
		"/api/simulate": "POST",
		"/api/probe":    "POST",
	} {
		if crossOrigin {
			methods += ", OPTIONS"
			mux.HandleFunc("OPTIONS "+path, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Access-Control-Allow-Methods", methods)
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.WriteHeader(http.StatusNoContent)
			})
		}
		mux.HandleFunc(path, methodOnly(methods))
	}
	apiNotFound := func(w http.ResponseWriter, _ *http.Request) { writeError(w, http.StatusNotFound, "未知 API") }
	mux.HandleFunc("/api", apiNotFound)
	mux.HandleFunc("/api/", apiNotFound)
	return mux
}

// decode reads exactly one JSON object with known fields, answering the error itself.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(v)
	if err == nil {
		var extra json.RawMessage
		switch tail := decoder.Decode(&extra); tail {
		case io.EOF:
		case nil:
			err = errors.New("请求体只能包含一个 JSON 对象")
		default:
			err = tail
		}
	}
	if err != nil {
		code := http.StatusBadRequest
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			code = http.StatusRequestEntityTooLarge
		}
		writeError(w, code, fmt.Sprintf("无效的模拟请求：%v", err))
		return false
	}
	return true
}

// writeRunError adds the failing input (zero-based step) or team slot when known.
func writeRunError(w http.ResponseWriter, err error) {
	body := map[string]any{"error": err.Error()}
	var step *timeline.StepError
	var member *timeline.TeamError
	switch {
	case errors.As(err, &step):
		body["step"], body["reason"] = step.Index, step.Err.Error()
	case errors.As(err, &member):
		body["slot"], body["reason"] = member.Slot, member.Err.Error()
	}
	writeJSON(w, http.StatusBadRequest, body)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func methodOnly(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", allow)
		writeError(w, http.StatusMethodNotAllowed, "请求方法不支持")
	}
}

func static(frontend fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			methodOnly("GET, HEAD")(w, r)
			return
		}
		name := strings.Trim(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		if frontend == nil || !fs.ValidPath(name) || strings.ContainsRune(name, '\\') {
			http.NotFound(w, r)
			return
		}
		info, err := fs.Stat(frontend, name)
		if err != nil || !info.Mode().IsRegular() {
			if path.Ext(name) != "" || (err == nil && info.IsDir()) || (err != nil && !errors.Is(err, fs.ErrNotExist)) {
				http.NotFound(w, r)
				return
			}
			name = "index.html"
		}
		http.ServeFileFS(w, r, frontend, name)
	})
}
