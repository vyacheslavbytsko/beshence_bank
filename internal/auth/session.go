package auth

import (
	"bank/internal/database/models"
	"crypto/sha256"
	"crypto/subtle"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const maxSessionNameLength = 255
const refreshRetryWindow = time.Minute

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

func IssueTokenPairForNewSession(db *gorm.DB, refreshJWTManager *JWT, accessJWTManager *JWT, account models.Account, sessionName string) (TokenPair, error) {
	sessionName = normalizeSessionName(sessionName)

	refreshTokenID := uuid.New()
	session := models.Session{
		AccountID:      account.ID,
		Name:           sessionName,
		RefreshTokenID: refreshTokenID,
	}

	var tokens TokenPair
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&session).Error; err != nil {
			return err
		}

		pair, err := generateTokenPairForSession(refreshJWTManager, accessJWTManager, session, time.Now().UTC())
		if err != nil {
			return err
		}

		tokens = pair
		return nil
	})
	if err != nil {
		return TokenPair{}, err
	}

	return tokens, nil
}

func IssueTokenPairForExistingSession(db *gorm.DB, refresh, access *JWT, accountID, sessionID, previousID, requestKey uuid.UUID) (TokenPair, error) {
	var tokens TokenPair
	err := db.Transaction(func(tx *gorm.DB) error {
		// Serialize rotations and retries, including requests handled by other instances.
		var session models.Session
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND account_id = ?", sessionID, accountID).First(&session).Error
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		if session.RefreshTokenID != previousID {
			tokens, err = retryTokenPair(refresh, access, session, previousID, requestKey, now)
			return err
		}

		issuedAt := now.Truncate(time.Second)
		session.RefreshTokenID = uuid.New()
		tokens, err = generateTokenPairForSession(refresh, access, session, issuedAt)
		if err != nil {
			return err
		}
		return tx.Model(&session).Updates(map[string]any{
			"refresh_token_id":   session.RefreshTokenID,
			"refresh_issued_at":  issuedAt,
			"refresh_retry_hash": retryHash(previousID, requestKey, tokens),
		}).Error
	})
	if err != nil {
		return TokenPair{}, err
	}

	return tokens, nil
}

func retryTokenPair(refresh, access *JWT, session models.Session, previousID, requestKey uuid.UUID, now time.Time) (TokenPair, error) {
	window := min(refreshRetryWindow, access.ttl, refresh.ttl)
	if session.RefreshIssuedAt == nil || !now.Before(session.RefreshIssuedAt.Add(window)) {
		return TokenPair{}, gorm.ErrRecordNotFound
	}

	// Re-sign the original claims. A changed signing key, TTL or token ID must
	// never produce a different pair for a retry.
	pair, err := generateTokenPairForSession(refresh, access, session, *session.RefreshIssuedAt)
	if err != nil {
		return TokenPair{}, err
	}
	if subtle.ConstantTimeCompare(session.RefreshRetryHash, retryHash(previousID, requestKey, pair)) != 1 {
		return TokenPair{}, gorm.ErrRecordNotFound
	}
	return pair, nil
}

func retryHash(previousID, requestKey uuid.UUID, pair TokenPair) []byte {
	sum := sha256.Sum256([]byte(previousID.String() + "\n" + requestKey.String() + "\n" + pair.RefreshToken + "\n" + pair.AccessToken))
	return sum[:]
}

func generateTokenPairForSession(refreshJWTManager, accessJWTManager *JWT, session models.Session, issuedAt time.Time) (TokenPair, error) {
	refreshToken, err := refreshJWTManager.generateToken(session.ID, session.AccountID, session.RefreshTokenID, issuedAt)
	if err != nil {
		return TokenPair{}, err
	}

	accessToken, err := accessJWTManager.generateToken(session.ID, session.AccountID, session.RefreshTokenID, issuedAt)
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		RefreshToken: refreshToken,
		AccessToken:  accessToken,
	}, nil
}

func normalizeSessionName(sessionName string) string {
	sessionName = strings.TrimSpace(sessionName)
	if sessionName == "" {
		return "unknown"
	}

	runes := []rune(sessionName)
	if len(runes) > maxSessionNameLength {
		return string(runes[:maxSessionNameLength])
	}

	return sessionName
}
