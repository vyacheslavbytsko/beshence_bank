package admin

import (
	"embed"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

//go:embed index.html panel.js
var assets embed.FS

func NewHandler(db *gorm.DB) *gin.Engine {
	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.RedirectTrailingSlash = false
	router.Use(gin.Recovery(), securityHeaders)

	files := http.FS(assets)
	router.StaticFileFS("/", "/", files)
	router.StaticFileFS("/panel.js", "/panel.js", files)

	router.Use(requireAdmin(db))
	router.GET("/registration", getRegistration(db))
	router.HEAD("/registration", getRegistration(db))
	router.PUT("/registration", putRegistration(db))
	return router
}
