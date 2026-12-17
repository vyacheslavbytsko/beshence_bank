package admin

import (
	"bank/internal/settings"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func securityHeaders(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Next()
}

func requireAdmin(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		username, password, ok := c.Request.BasicAuth()
		if !ok {
			c.Header("WWW-Authenticate", `Basic realm="Bank admin", charset="UTF-8"`)
			c.Abort()
			c.String(http.StatusUnauthorized, "unauthorized\n")
			return
		}

		valid, err := settings.VerifyAdminCredentials(db.WithContext(c.Request.Context()), username, password)
		if err != nil {
			c.Abort()
			c.String(http.StatusInternalServerError, "failed to verify admin credentials\n")
			return
		}
		if !valid {
			c.Abort()
			c.String(http.StatusUnauthorized, "unauthorized\n")
			return
		}
		c.Next()
	}
}
