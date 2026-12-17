package auth

import (
	"bank/internal/api"
	"bank/internal/auth"
	"bank/internal/database/models"
	"bank/internal/settings"
	"errors"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type registerRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

func RegisterV1(deps *api.Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		if deps == nil || deps.DB == nil || deps.AccessJWTManager == nil || deps.RefreshJWTManager == nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"err":    "UNKNOWN",
				"errmsg": "auth is not configured",
			})
			return
		}

		methods, err := settings.EnabledRegistrationMethods(deps.DB.WithContext(c.Request.Context()))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"err": "REGISTRATION_SETTINGS_UNAVAILABLE"})
			return
		}
		if !slices.Contains(methods, settings.UsernameAndPassword) {
			c.JSON(http.StatusForbidden, gin.H{"err": "REGISTRATION_METHOD_DISABLED"})
			return
		}

		var request registerRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"err":    "UNKNOWN",
				"errmsg": "invalid request body",
			})
			return
		}

		passwordHash, err := auth.HashPassword(request.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"err":    "UNKNOWN",
				"errmsg": "failed to hash password",
			})
			return
		}

		account := models.Account{
			Username:     request.Username,
			PasswordHash: passwordHash,
		}

		if err := deps.DB.Create(&account).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				c.JSON(http.StatusConflict, gin.H{
					"err":    "UNKNOWN",
					"errmsg": "username is already taken",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"err":    "UNKNOWN",
				"errmsg": "failed to create account",
			})
			return
		}

		tokens, err := auth.IssueTokenPairForNewSession(deps.DB, deps.RefreshJWTManager, deps.AccessJWTManager, account, c.GetHeader("User-Agent"))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"err":    "UNKNOWN",
				"errmsg": "failed to generate tokens",
			})
			return
		}

		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusCreated, gin.H{
			"err":           "0",
			"id":            account.ID,
			"username":      account.Username,
			"refresh_token": tokens.RefreshToken,
			"access_token":  tokens.AccessToken,
		})
	}
}
