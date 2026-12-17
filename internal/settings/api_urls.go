package settings

import (
	"bank/internal/database/models"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"

	"gorm.io/gorm"
)

const (
	SettingPublicURLs = "bank_public_urls"
	gatewayURL        = "gateway://gateway.beshence.com"
)

var (
	apiUrls  []string
	apiMutex sync.RWMutex
)

func InitAPIUrls(db *gorm.DB) error {
	var row models.Setting
	result := db.Where("key = ?", SettingPublicURLs).Limit(1).Find(&row)
	if result.Error != nil {
		return result.Error
	}

	var public []string
	if result.RowsAffected != 0 {
		if err := json.Unmarshal([]byte(row.Value), &public); err != nil || public == nil {
			return errors.New("bank_public_urls must be a JSON array of strings")
		}
	}

	urls := make([]string, 0, len(public)+1)
	for _, raw := range public {
		url := strings.TrimSpace(raw)
		if url != "" && url != gatewayURL && !slices.Contains(urls, url) {
			urls = append(urls, url)
		}
	}
	urls = append(urls, gatewayURL)

	apiMutex.Lock()
	apiUrls = urls
	apiMutex.Unlock()
	return nil
}

func GetAPIUrls() []string {
	apiMutex.RLock()
	defer apiMutex.RUnlock()
	return slices.Clone(apiUrls)
}
