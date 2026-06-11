package middleware

import (
	"github.com/gin-gonic/gin"
)

type SecurityConfig struct {
	CSP string
}

func SecurityHeaders(cfg SecurityConfig) gin.HandlerFunc {
	csp := cfg.CSP
	if csp == "" {
		csp = "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"
	}

	return func(c *gin.Context) {
		c.Header("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=(), payment=(), usb=(), fullscreen=()")
		c.Header("Content-Security-Policy", csp)
		c.Next()
	}
}
