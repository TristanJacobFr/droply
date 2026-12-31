package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPagesShowEmbeddedVersion(t *testing.T) {
	router := gin.New()
	RegisterRoutes(router, 2<<30)
	for _, path := range []string{"/", "/file.html", "/my-files.html"} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if response.Code != http.StatusOK {
				t.Fatalf("unexpected status: %d", response.Code)
			}
			if !strings.Contains(response.Body.String(), "Droply "+Version()) {
				t.Fatalf("version %q is missing from page", Version())
			}
		})
	}
}

func TestUploadLimitRenderedFromConfiguration(t *testing.T) {
	router := gin.New()
	RegisterRoutes(router, 5<<20)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(response.Body.String(), "5 Mio maximum") || !strings.Contains(response.Body.String(), `data-max-upload-bytes="5242880"`) {
		t.Fatalf("configured upload limit not rendered")
	}
}
