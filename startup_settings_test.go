package main

import (
	"bank/internal/database/models"
	"bank/internal/settings"
	"encoding/base64"
	"slices"
	"testing"
	"time"
)

func TestStartupSettingsDefaults(t *testing.T) {
	db := integrationTestDB(t)
	if err := settings.InitAPIUrls(db); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(settings.GetAPIUrls(), []string{"gateway://gateway.beshence.com"}) {
		t.Fatal("expected only the gateway when public URLs are absent")
	}

	// Simultaneous initializations and a subsequent restart must all use the stored secret.
	type result struct {
		cfg settings.JWTConfig
		err error
	}
	results := make(chan result, 4)
	for range cap(results) {
		go func() {
			cfg, err := settings.LoadJWTConfig(db)
			results <- result{cfg, err}
		}()
	}
	var secret string
	for range cap(results) {
		r := <-results
		if r.err != nil {
			t.Error(r.err)
			continue
		}
		if r.cfg.AccessTTL != time.Hour || r.cfg.RefreshTTL != 7*24*time.Hour {
			t.Error("unexpected default token lifetimes")
		}
		if secret == "" {
			secret = r.cfg.Secret
		} else if secret != r.cfg.Secret {
			t.Error("concurrent initializations returned different secrets")
		}
	}
	raw, err := base64.RawURLEncoding.DecodeString(secret)
	if err != nil || len(raw) != 32 {
		t.Fatal("expected a 32-byte random key encoded as Base64url")
	}

	var rows []models.Setting
	if err := db.Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Key != settings.SettingJWTSecret || rows[0].Value != secret {
		t.Fatal("only the generated secret should be saved")
	}
	cfg, err := settings.LoadJWTConfig(db)
	if err != nil || cfg.Secret != secret {
		t.Fatal("failed to reuse stored secret")
	}
}

func TestStoredStartupSettings(t *testing.T) {
	db := integrationTestDB(t)
	const secret = "existing-test-signing-key"
	err := db.Create(&[]models.Setting{
		{Key: settings.SettingJWTSecret, Value: secret},
		{Key: settings.SettingAccessJWTTTLSeconds, Value: "120"},
		{Key: settings.SettingRefreshJWTTTLSeconds, Value: "45678"},
		{Key: settings.SettingPublicURLs, Value: `[" https://bank.example/api ", "", "https://bank.example/api", "gateway://gateway.beshence.com", "https://other.example/api"]`},
	}).Error
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := settings.LoadJWTConfig(db)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Secret != secret || cfg.AccessTTL != 120*time.Second || cfg.RefreshTTL != 45678*time.Second {
		t.Fatal("stored JWT settings were not applied")
	}
	if err := settings.InitAPIUrls(db); err != nil {
		t.Fatal(err)
	}
	want := []string{"https://bank.example/api", "https://other.example/api", "gateway://gateway.beshence.com"}
	if !slices.Equal(settings.GetAPIUrls(), want) {
		t.Fatal("unexpected public URL list")
	}
}

func TestInvalidStartupSettings(t *testing.T) {
	db := integrationTestDB(t)
	for _, row := range []models.Setting{
		{Key: settings.SettingJWTSecret, Value: ""},
		{Key: settings.SettingAccessJWTTTLSeconds, Value: "0"},
		{Key: settings.SettingRefreshJWTTTLSeconds, Value: "9223372037"},
		{Key: settings.SettingPublicURLs, Value: "null"},
	} {
		if err := db.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
		var err error
		if row.Key == settings.SettingPublicURLs {
			err = settings.InitAPIUrls(db)
		} else {
			_, err = settings.LoadJWTConfig(db)
		}
		if err == nil {
			t.Errorf("expected an error for %s", row.Key)
		}
		if err := db.Delete(&row).Error; err != nil {
			t.Fatal(err)
		}
	}
}
