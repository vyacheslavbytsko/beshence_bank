package settings

import (
	"bank/internal/auth"
	"bank/internal/database/models"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	SettingAdminUsername     = "bank_admin_username"
	SettingAdminPasswordHash = "bank_admin_password_hash"
)

func adminSettings(db *gorm.DB) *gorm.DB {
	return db.Model(&models.Setting{}).Where("key IN (?, ?)", SettingAdminUsername, SettingAdminPasswordHash)
}

func InitAdminCredentials(db *gorm.DB) error {
	var count int64
	if err := adminSettings(db).Count(&count).Error; err != nil {
		return err
	}
	if count == 2 {
		return nil
	}

	hash, err := auth.HashPassword("admin")
	if err != nil {
		return err
	}
	// Preserve existing settings, including those created by another instance.
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&[]models.Setting{
		{Key: SettingAdminUsername, Value: "admin"},
		{Key: SettingAdminPasswordHash, Value: hash},
	}).Error
}

func VerifyAdminCredentials(db *gorm.DB, username, password string) (bool, error) {
	var rows []models.Setting
	if err := adminSettings(db).Find(&rows).Error; err != nil {
		return false, err
	}
	var login, hash string
	for _, row := range rows {
		switch row.Key {
		case SettingAdminUsername:
			login = row.Value
		case SettingAdminPasswordHash:
			hash = row.Value
		}
	}
	if login == "" || hash == "" {
		return false, errors.New("incomplete admin credentials")
	}
	valid, err := auth.VerifyPassword(password, hash)
	return valid && username == login, err
}
