package admin

import (
	"bank/internal/settings"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func getRegistration(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		enabled, err := settings.EnabledRegistrationMethods(db.WithContext(c.Request.Context()))
		if err != nil {
			c.String(http.StatusInternalServerError, "failed to read registration settings\n")
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"available": settings.RegistrationMethods(),
			"enabled":   enabled,
		})
	}
}

func putRegistration(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Decode the entire body to reject trailing JSON and enforce the size limit.
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		body, err := c.GetRawData()
		var methods []string
		if err != nil || json.Unmarshal(body, &methods) != nil {
			c.String(http.StatusBadRequest, "expected a JSON array\n")
			return
		}

		err = settings.SetRegistrationMethods(db.WithContext(c.Request.Context()), methods)
		switch {
		case errors.Is(err, settings.ErrInvalidRegistrationMethods):
			c.String(http.StatusBadRequest, "invalid registration methods\n")
		case err != nil:
			c.String(http.StatusInternalServerError, "failed to save registration settings\n")
		default:
			c.Status(http.StatusNoContent)
		}
	}
}
