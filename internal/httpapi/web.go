package httpapi

import (
	"bytes"
	"html/template"
	"io/fs"
	"net/http"
	"strings"

	"github.com/TristanJacobFr/DroplyBackend/internal/web"
	"github.com/gin-gonic/gin"
)

func registerWebRoutes(router *gin.Engine) {
	assets := web.Assets()
	server := http.FileServer(http.FS(assets))
	templates := template.Must(template.ParseFS(assets, "index.html", "file.html", "my-files.html"))
	pages := make(map[string][]byte, 3)
	for _, name := range []string{"index.html", "file.html", "my-files.html"} {
		var body bytes.Buffer
		if err := templates.ExecuteTemplate(&body, name, struct{ Version string }{web.Version()}); err != nil {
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
