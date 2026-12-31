package middleware

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// ProtectSessionWrites rejects browser-originated cross-origin requests that
// carry session cookies. Public anonymous uploads and non-browser clients remain usable.
func ProtectSessionWrites(publicOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, _ := c.Cookie("session")
		if token == "" {
			c.Next()
			return
		}
		origin := c.GetHeader("Origin")
		expected := publicOrigin
		if expected == "" {
			scheme := "http"
			if c.Request.TLS != nil {
				scheme = "https"
			}
			expected = scheme + "://" + c.Request.Host
		}
		if c.GetHeader("Sec-Fetch-Site") == "cross-site" || (origin != "" && !sameOrigin(origin, expected)) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Cross-origin session request", "code": "FORBIDDEN"})
			return
		}
		c.Next()
	}
}

func sameOrigin(origin, expected string) bool {
	actual, err := url.Parse(origin)
	if err != nil || actual.User != nil || actual.Path != "" || actual.RawQuery != "" || actual.Fragment != "" {
		return false
	}
	target, err := url.Parse(expected)
	return err == nil && strings.EqualFold(actual.Scheme, target.Scheme) && strings.EqualFold(actual.Host, target.Host)
}
