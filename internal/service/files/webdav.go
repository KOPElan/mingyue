package files

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"golang.org/x/net/webdav"

	"github.com/KOPElan/mingyue/internal/store"
)

// WebDAVServer serves /dav using built-in Go WebDAV authenticated via Basic Auth
// against the single-host owner credentials in SQLite (with a short bcrypt cache).
type WebDAVServer struct {
	store      *store.Store
	lockSystem webdav.LockSystem

	cacheMu   sync.RWMutex
	authCache map[string]time.Time
}

// NewWebDAVServer initializes the dynamic zero-dependency WebDAV handler.
func NewWebDAVServer(st *store.Store) *WebDAVServer {
	return &WebDAVServer{
		store:      st,
		lockSystem: webdav.NewMemLS(),
		authCache:  make(map[string]time.Time),
	}
}

func (w *WebDAVServer) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	cfg, err := w.store.GetWebDAVSettings(r.Context())
	if err != nil || !cfg.Enabled {
		http.Error(rw, "MingYue built-in WebDAV is disabled. Enable it in File Manager -> WebDAV settings.", http.StatusNotFound)
		return
	}

	username, password, ok := r.BasicAuth()
	if !ok || !w.verifyBasicAuth(r, username, password) {
		rw.Header().Set("WWW-Authenticate", `Basic realm="MingYue WebDAV"`)
		http.Error(rw, "Unauthorized", http.StatusUnauthorized)
		return
	}

	h := &webdav.Handler{
		Prefix:     "/dav",
		FileSystem: webdav.Dir(cfg.RootDir),
		LockSystem: w.lockSystem,
	}
	h.ServeHTTP(rw, r)
}

func (w *WebDAVServer) verifyBasicAuth(r *http.Request, username, password string) bool {
	if username == "" || password == "" {
		return false
	}
	sum := sha256.Sum256([]byte(username + "\x00" + password))
	key := hex.EncodeToString(sum[:])

	now := time.Now()
	w.cacheMu.RLock()
	exp, hit := w.authCache[key]
	w.cacheMu.RUnlock()
	if hit && now.Before(exp) {
		return true
	}

	if _, err := w.store.Authenticate(r.Context(), username, password); err != nil {
		return false
	}

	w.cacheMu.Lock()
	w.authCache[key] = now.Add(30 * time.Second)
	w.cacheMu.Unlock()
	return true
}
