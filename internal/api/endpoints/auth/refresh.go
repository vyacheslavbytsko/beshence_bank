package auth

import (
	"bank/internal/api"
	"bank/internal/auth"
	"bank/internal/database/models"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func refreshRequestKey(headers http.Header) (uuid.UUID, bool) {
	values := headers.Values("Idempotency-Key")
	if len(values) != 1 {
		return uuid.Nil, false
	}
	// Accept either a quoted HTTP field string or a bare UUID.
	value := values[0]
	if len(value) == 38 && value[0] == '"' && value[37] == '"' {
		value = value[1:37]
	}
	if len(value) != 36 {
		return uuid.Nil, false
	}
	key, err := uuid.Parse(value)
	return key, err == nil && key.Version() == 4 && key.Variant() == uuid.RFC4122
}

func RefreshV1(deps *api.Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		if deps == nil || deps.DB == nil || deps.AccessJWTManager == nil || deps.RefreshJWTManager == nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"err":    "UNKNOWN",
				"errmsg": "auth is not configured",
			})
			return
		}

		accountID, ok := auth.GetCurrentAccount(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"err":    "UNAUTHORIZED",
				"errmsg": "unauthorized",
			})
			return
		}

		sessionID, refreshTokenID, ok := auth.GetCurrentSession(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"err":    "UNAUTHORIZED",
				"errmsg": "unauthorized",
			})
			return
		}

		requestKey, ok := refreshRequestKey(c.Request.Header)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{
				"err":    "INVALID_IDEMPOTENCY_KEY",
				"errmsg": "Idempotency-Key must be a UUIDv4",
			})
			return
		}

		// TODO: use middleware
		var account models.Account
		if err := deps.DB.Select("id", "username").Where("id = ?", accountID.String()).First(&account).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusUnauthorized, gin.H{
					"err":    "UNAUTHORIZED",
					"errmsg": "unauthorized",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"err":    "UNKNOWN",
				"errmsg": "failed to load account",
			})
			return
		}

		tokens, err := auth.IssueTokenPairForExistingSession(
			deps.DB, deps.RefreshJWTManager, deps.AccessJWTManager,
			accountID, sessionID, refreshTokenID, requestKey,
		)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusUnauthorized, gin.H{
					"err":    "UNAUTHORIZED",
					"errmsg": "refresh token is no longer valid",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"err":    "UNKNOWN",
				"errmsg": "failed to generate tokens",
			})
			return
		}

		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{
			"err":           "0",
			"id":            account.ID,
			"username":      account.Username,
			"refresh_token": tokens.RefreshToken,
			"access_token":  tokens.AccessToken,
		})
	}
}
