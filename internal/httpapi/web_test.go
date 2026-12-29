package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestEmbeddedWebRoutes(t *testing.T) {
	t.Chdir(t.TempDir())
	gin.SetMode(gin.TestMode)
	router := NewRouter(nil, nil, nil, false)
	cases := []struct {
		path        string
		status      int
		contentType string
		contains    string
	}{
		{"/", http.StatusOK, "text/html", "Droply"},
		{"/file.html", http.StatusOK, "text/html", "Votre fichier"},
		{"/src/style.css", http.StatusOK, "text/css", ".auth-controls"},
		{"/src/js/auth.js", http.StatusOK, "javascript", "/api/v1"},
		{"/src/", http.StatusNotFound, "", ""},
		{"/data/droply.db", http.StatusNotFound, "", ""},
	}
	for _, test := range cases {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			if response.Code != test.status || (test.contentType != "" && !strings.Contains(response.Header().Get("Content-Type"), test.contentType)) || !strings.Contains(response.Body.String(), test.contains) {
				t.Fatalf("%s: %d, %s", test.path, response.Code, response.Header().Get("Content-Type"))
			}
		})
	}
}
