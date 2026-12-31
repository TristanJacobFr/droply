package web

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, maxUploadBytes int64) {
	assets := Assets()
	server := http.FileServer(http.FS(assets))
	templates := template.Must(template.ParseFS(assets, "index.html", "file.html", "my-files.html"))
	pages := make(map[string][]byte, 3)
	for _, name := range []string{"index.html", "file.html", "my-files.html"} {
		var body bytes.Buffer
		if err := templates.ExecuteTemplate(&body, name, struct {
			Version        string
			MaxUploadBytes int64
			MaxUploadLabel string
		}{Version(), maxUploadBytes, uploadLabel(maxUploadBytes)}); err != nil {
			panic(err)
		}
		pages[name] = body.Bytes()
	}
	serve := func(c *gin.Context) {
		name := strings.TrimPrefix(c.Request.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		if page, ok := pages[name]; ok {
			c.Data(http.StatusOK, "text/html; charset=utf-8", page)
			return
		}
		info, err := fs.Stat(assets, name)
		if err != nil || info.IsDir() {
			c.Status(http.StatusNotFound)
			return
		}
		server.ServeHTTP(c.Writer, c.Request)
	}
	for _, path := range []string{"/", "/index.html", "/file.html", "/my-files.html", "/src/*filepath"} {
		router.GET(path, serve)
		router.HEAD(path, serve)
	}
}

func uploadLabel(bytes int64) string {
	switch {
	case bytes >= 1<<30 && bytes%(1<<30) == 0:
		return fmt.Sprintf("%d Gio", bytes/(1<<30))
	case bytes >= 1<<20 && bytes%(1<<20) == 0:
		return fmt.Sprintf("%d Mio", bytes/(1<<20))
	case bytes >= 1<<10 && bytes%(1<<10) == 0:
		return fmt.Sprintf("%d Kio", bytes/(1<<10))
	default:
		return fmt.Sprintf("%d octets", bytes)
	}
}
