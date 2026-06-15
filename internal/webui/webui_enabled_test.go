//go:build ui

package webui

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestResolveAsset(t *testing.T) {
	root := fstest.MapFS{
		"setup/index.html":           {Data: []byte("setup")},
		"_next/static/chunks/app.js": {Data: []byte("asset")},
	}
	tests := []struct{ request, want string }{
		{"/setup/", "setup/index.html"},
		{"/_next/static/chunks/app.js", "_next/static/chunks/app.js"},
	}
	for _, test := range tests {
		got, err := resolveAsset(root, test.request)
		if err != nil {
			t.Fatalf("resolveAsset(%q): %v", test.request, err)
		}
		if got != test.want {
			t.Fatalf("resolveAsset(%q)=%q want %q", test.request, got, test.want)
		}
	}
	if _, err := resolveAsset(root, "/missing.js"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected missing asset error, got %v", err)
	}
}

func TestAssetContentType(t *testing.T) {
	if got := assetContentType("app.css"); !strings.HasPrefix(got, "text/css") {
		t.Fatalf("css content type=%q", got)
	}
	if got := assetContentType("app.js"); !strings.Contains(got, "javascript") {
		t.Fatalf("javascript content type=%q", got)
	}
}
