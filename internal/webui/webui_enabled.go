//go:build ui

package webui

import (
	"embed"
	"errors"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
)

// The all: prefix is required because Go's default directory embedding skips
// files and directories whose names begin with '_' or '.'. Next.js places all
// browser assets under _next, so omitting all: embeds HTML but no CSS or JS.
//
//go:embed all:dist
var assets embed.FS

func Enabled() bool { return true }

func Handler() http.Handler {
	root, err := fs.Sub(assets, "dist/admin")
	if err != nil {
		panic(err)
	}
	if info, err := fs.Stat(root, "_next/static"); err != nil || !info.IsDir() {
		panic("qlytt: embedded web console is missing _next/static assets")
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w)
		assetPath, err := resolveAsset(root, r.URL.Path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to read embedded asset", http.StatusInternalServerError)
			return
		}

		body, err := fs.ReadFile(root, assetPath)
		if err != nil {
			http.Error(w, "failed to read embedded asset", http.StatusInternalServerError)
			return
		}
		if strings.HasPrefix(assetPath, "_next/static/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		if contentType := assetContentType(assetPath); contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		if r.Method != http.MethodHead {
			_, _ = w.Write(body)
		}
	})
}

func resolveAsset(root fs.FS, requestPath string) (string, error) {
	clean := strings.TrimPrefix(path.Clean("/"+requestPath), "/")
	if clean == "." {
		clean = ""
	}
	candidates := []string{clean}
	if clean == "" || strings.HasSuffix(requestPath, "/") {
		candidates = []string{path.Join(clean, "index.html")}
	} else if path.Ext(clean) == "" {
		candidates = append(candidates, path.Join(clean, "index.html"))
	}
	for _, candidate := range candidates {
		if candidate == "" || candidate == "." {
			continue
		}
		info, err := fs.Stat(root, candidate)
		if err == nil && !info.IsDir() {
			return candidate, nil
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
	}
	return "", fs.ErrNotExist
}

func assetContentType(assetPath string) string {
	if contentType := mime.TypeByExtension(path.Ext(assetPath)); contentType != "" {
		return contentType
	}
	switch path.Ext(assetPath) {
	case ".css":
		return "text/css; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".html":
		return "text/html; charset=utf-8"
	default:
		return ""
	}
}

func setSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; font-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
}
