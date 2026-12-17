package settings

import (
	"bank/internal/database/models"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	SettingJWTSecret            = "bank_jwt_secret"
	SettingAccessJWTTTLSeconds  = "bank_access_jwt_ttl_seconds"
	SettingRefreshJWTTTLSeconds = "bank_refresh_jwt_ttl_seconds"
)

type JWTConfig struct {
	Secret     string `json:"-"`
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func LoadJWTConfig(db *gorm.DB) (JWTConfig, error) {
	var rows []models.Setting
	keys := []string{SettingJWTSecret, SettingAccessJWTTTLSeconds, SettingRefreshJWTTTLSeconds}
	if err := db.Where("key IN ?", keys).Find(&rows).Error; err != nil {
		return JWTConfig{}, err
	}

	cfg := JWTConfig{AccessTTL: time.Hour, RefreshTTL: 7 * 24 * time.Hour}
	hasSecret := false
	for _, row := range rows {
		switch row.Key {
		case SettingJWTSecret:
			hasSecret = true
			cfg.Secret = row.Value
		case SettingAccessJWTTTLSeconds, SettingRefreshJWTTTLSeconds:
			ttl, err := parseJWTDuration(row.Value)
			if err != nil {
				return JWTConfig{}, fmt.Errorf("%s: %w", row.Key, err)
			}
			if row.Key == SettingAccessJWTTTLSeconds {
				cfg.AccessTTL = ttl
			} else {
				cfg.RefreshTTL = ttl
			}
		}
	}
	if !hasSecret {
		secret, err := createJWTSecret(db)
		if err != nil {
			return JWTConfig{}, err
		}
		cfg.Secret = secret
	}
	if strings.TrimSpace(cfg.Secret) == "" || cfg.Secret == "change_me_to_a_long_random_secret" {
		return JWTConfig{}, errors.New("invalid bank_jwt_secret")
	}
	return cfg, nil
}

func parseJWTDuration(value string) (time.Duration, error) {
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil || seconds <= 0 || seconds > math.MaxInt64/int64(time.Second) {
		return 0, errors.New("expected a positive duration in whole seconds")
	}
	return time.Duration(seconds) * time.Second, nil
}

func createJWTSecret(db *gorm.DB) (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	row := models.Setting{Key: SettingJWTSecret, Value: base64.RawURLEncoding.EncodeToString(raw[:])}
	result := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&row)
	if result.Error != nil {
		return "", result.Error
	}
	if result.RowsAffected == 0 {
		// Another instance initialized the secret first. Use the same key on every instance.
		if err := db.First(&row, "key = ?", SettingJWTSecret).Error; err != nil {
			return "", err
		}
	}
	return row.Value, nil
}
