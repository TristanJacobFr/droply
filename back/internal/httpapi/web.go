package httpapi

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/TristanJacobFr/DroplyBackend/internal/web"
	"github.com/gin-gonic/gin"
)

func registerWebRoutes(router *gin.Engine) {
	assets := web.Assets()
	server := http.FileServer(http.FS(assets))
	serve := func(c *gin.Context) {
		name := strings.TrimPrefix(c.Request.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		info, err := fs.Stat(assets, name)
		if err != nil || info.IsDir() {
			c.Status(http.StatusNotFound)
			return
		}
		server.ServeHTTP(c.Writer, c.Request)
	}
	for _, path := range []string{"/", "/index.html", "/file.html", "/src/*filepath"} {
		router.GET(path, serve)
		router.HEAD(path, serve)
	}
}
