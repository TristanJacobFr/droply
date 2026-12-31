package web

import (
	"bytes"
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AdminPage renders the page for a route protected by the HTTP authorization middleware.
func AdminPage() gin.HandlerFunc {
	page := template.Must(template.ParseFS(Assets(), "admin.html"))
	var body bytes.Buffer
	if err := page.ExecuteTemplate(&body, "admin.html", struct{ Version string }{Version()}); err != nil {
		panic(err)
	}
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Data(http.StatusOK, "text/html; charset=utf-8", body.Bytes())
	}
}
