package middleware

import "github.com/gin-gonic/gin"

func SecurityHeaders(secure bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if secure {
			c.Header("Strict-Transport-Security", "max-age=31536000")
		}
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Permissions-Policy",
			"camera=(), microphone=(), geolocation=()")
		c.Header("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self'; "+
				"style-src 'self'; "+
				"img-src 'self' data:; "+
				"object-src 'none'; "+
				"frame-ancestors 'none'; "+
				"base-uri 'none'; "+
				"form-action 'self'")

		c.Next()
	}
}
