package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TristanJacobFr/DroplyBackend/internal/web"
	"github.com/gin-gonic/gin"
)

func TestPagesShowEmbeddedVersion(t *testing.T) {
	router := gin.New()
	registerWebRoutes(router)
	for _, path := range []string{"/", "/file.html", "/my-files.html"} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if response.Code != http.StatusOK {
				t.Fatalf("unexpected status: %d", response.Code)
			}
			if !strings.Contains(response.Body.String(), "Droply "+web.Version()) {
				t.Fatalf("version %q is missing from page", web.Version())
			}
		})
	}
}
