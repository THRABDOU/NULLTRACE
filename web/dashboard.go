//go:build dashboard

// Package web serves only the embedded production dashboard.
package web

import (
	"embed"
	"net/http"
	"path"
	"regexp"
)

//go:embed dist/index.html dist/assets/*
var assets embed.FS
var allowed = regexp.MustCompile(`^/assets/[a-zA-Z0-9_.-]+\.(css|js|woff2?)$`)

func Serve(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != "GET" && r.Method != "HEAD" {
		return false
	}
	p := r.URL.Path
	if p == "/" || p == "/launch" {
		p = "/index.html"
	} else if p != "/assets/licenses.txt" && !allowed.MatchString(p) {
		return false
	}
	data, e := assets.ReadFile("dist" + p)
	if e != nil {
		return false
	}
	types := map[string]string{
		".txt":   "text/plain; charset=utf-8",
		".js":    "text/javascript",
		".html":  "text/html; charset=utf-8",
		".css":   "text/css",
		".woff":  "font/woff",
		".woff2": "font/woff2",
	}
	w.Header().Set("Content-Type", types[path.Ext(p)])
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	if r.Method == "GET" {
		_, _ = w.Write(data)
	} else {
		w.WriteHeader(200)
	}
	return true
}

const Embedded = true
