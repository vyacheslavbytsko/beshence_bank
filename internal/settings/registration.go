package settings

import (
	"bank/internal/database/models"
	"encoding/json"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	SettingRegistrationMethods = "bank_registration_methods"
	UsernameAndPassword        = "usernameAndPassword"
)

type RegistrationMethod struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Only list methods with a registration handler that enforces the setting.
func RegistrationMethods() []RegistrationMethod {
	return []RegistrationMethod{
		{ID: UsernameAndPassword, Label: "Username and password"},
	}
}

var ErrInvalidRegistrationMethods = errors.New("invalid registration methods")

func validateRegistrationMethods(methods []string, available []RegistrationMethod) error {
	if methods == nil || len(methods) > len(available) {
		return ErrInvalidRegistrationMethods
	}
	remaining := make(map[string]bool, len(available))
	for _, method := range available {
		remaining[method.ID] = true
	}
	for _, id := range methods {
		if !remaining[id] {
			return ErrInvalidRegistrationMethods
		}
		delete(remaining, id)
	}
	return nil
}

// An absent setting preserves the original behavior. An explicit [] disables signup.
func EnabledRegistrationMethods(db *gorm.DB) ([]string, error) {
	var setting models.Setting
	result := db.Where("key = ?", SettingRegistrationMethods).Limit(1).Find(&setting)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return []string{UsernameAndPassword}, nil
	}
	var methods []string
	if err := json.Unmarshal([]byte(setting.Value), &methods); err != nil {
		return nil, err
	}
	if err := validateRegistrationMethods(methods, RegistrationMethods()); err != nil {
		return nil, err
	}
	return methods, nil
}

func SetRegistrationMethods(db *gorm.DB, methods []string) error {
	if err := validateRegistrationMethods(methods, RegistrationMethods()); err != nil {
		return err
	}
	data, err := json.Marshal(methods)
	if err != nil {
		return err
	}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value"}),
	}).Create(&models.Setting{Key: SettingRegistrationMethods, Value: string(data)}).Error
}
