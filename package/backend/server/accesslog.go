package server

import (
	"net"
	"net/http"
	"path"
	"strings"
	"time"
)

// Access is one finished request, for the server's log.
type Access struct {
	Time     time.Time
	Method   string
	Path     string
	Status   int
	Duration time.Duration
	Remote   string // client IP
}

// LogRequests passes API calls and page loads to record once they finish.
// Static assets and CORS preflights are left out: a page load fetches dozens
// of files, and every cross-origin POST is preceded by an OPTIONS request.
func LogRequests(next http.Handler, record func(Access)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		isAPI := p == "/api" || strings.HasPrefix(p, "/api/")
		if r.Method == http.MethodOptions || !(isAPI || path.Ext(p) == "") {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		if rec.status == 0 {
			rec.status = http.StatusOK
		}
		remote, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			remote = r.RemoteAddr
		}
		record(Access{Time: start, Method: r.Method, Path: p, Status: rec.status, Duration: time.Since(start), Remote: remote})
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	if r.status == 0 {
		r.status = code
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the connection's own writer.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
