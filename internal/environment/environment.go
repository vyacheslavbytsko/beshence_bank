package environment

import (
	"errors"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

var (
	ErrHostRequired        = errors.New("BANK_HOST is required")
	ErrPortRequired        = errors.New("BANK_PORT is required")
	ErrPortInvalid         = errors.New("BANK_PORT must be an integer from 1 to 65535")
	ErrAdminHostRequired   = errors.New("BANK_ADMIN_HOST is required")
	ErrAdminPortRequired   = errors.New("BANK_ADMIN_PORT is required")
	ErrAdminPortInvalid    = errors.New("BANK_ADMIN_PORT must be an integer from 1 to 65535")
	ErrDatabaseURLRequired = errors.New("BANK_DATABASE_URL is required")
	ErrDatabaseURLInvalid  = errors.New("BANK_DATABASE_URL is invalid")
)

type Env struct {
	Host        string
	Port        int
	AdminHost   string
	AdminPort   int
	DatabaseURL string
}

func Load() (Env, error) {
	_ = godotenv.Load()

	databaseUrl, err := resolveDatabaseURL()
	if err != nil {
		return Env{}, err
	}

	host := strings.TrimSpace(os.Getenv("BANK_HOST"))
	if host == "" {
		return Env{}, ErrHostRequired
	}
	adminHost := strings.TrimSpace(os.Getenv("BANK_ADMIN_HOST"))
	if adminHost == "" {
		return Env{}, ErrAdminHostRequired
	}

	port, err := requiredPort("BANK_PORT", ErrPortRequired, ErrPortInvalid)
	if err != nil {
		return Env{}, err
	}
	adminPort, err := requiredPort("BANK_ADMIN_PORT", ErrAdminPortRequired, ErrAdminPortInvalid)
	if err != nil {
		return Env{}, err
	}

	return Env{
		Host:        host,
		Port:        port,
		AdminHost:   adminHost,
		AdminPort:   adminPort,
		DatabaseURL: databaseUrl,
	}, nil
}

func requiredPort(key string, missing, invalid error) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return 0, missing
	}
	port, err := strconv.Atoi(raw)
	if err != nil || port < 1 || port > 65535 {
		return 0, invalid
	}
	return port, nil
}

func resolveDatabaseURL() (string, error) {
	databaseURL := strings.TrimSpace(os.Getenv("BANK_DATABASE_URL"))
	if databaseURL == "" {
		return "", ErrDatabaseURLRequired
	}

	parsedURL, err := url.Parse(databaseURL)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" {
		return "", ErrDatabaseURLInvalid
	}

	return databaseURL, nil
}
