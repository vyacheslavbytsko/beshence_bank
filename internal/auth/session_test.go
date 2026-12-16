package auth

import (
	"bank/internal/database/models"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestRefreshRetryWindow(t *testing.T) {
	issuedAt := time.Unix(1700000000, 0).UTC()
	session := models.Session{
		ID: uuid.New(), AccountID: uuid.New(), RefreshTokenID: uuid.New(),
		RefreshIssuedAt: &issuedAt,
	}
	previousID, key := uuid.New(), uuid.New()
	refresh := NewJWTManager("test", time.Hour, TokenTypeRefresh)
	access := NewJWTManager("test", 5*time.Minute, TokenTypeAccess)
	pair, err := generateTokenPairForSession(refresh, access, session, issuedAt)
	if err != nil {
		t.Fatal(err)
	}
	session.RefreshRetryHash = retryHash(previousID, key, pair)
	retry, err := retryTokenPair(refresh, access, session, previousID, key, issuedAt.Add(59*time.Second))
	if err != nil || retry != pair {
		t.Fatalf("expected the original pair before expiry, got error %v", err)
	}
	_, err = retryTokenPair(refresh, access, session, previousID, key, issuedAt.Add(time.Minute))
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected rejection at expiry, got %v", err)
	}
}
