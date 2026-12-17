package main

import (
	"bank/internal/api"
	"bank/internal/api/versioning"
	"bank/internal/auth"
	"bank/internal/database"
	"bank/internal/database/models"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestRefreshPreflight(t *testing.T) {
	router := newRouter(&api.Dependencies{})
	req := httptest.NewRequest(http.MethodOptions, "/api/auth/refresh", nil)
	req.Header.Set("Origin", "https://app.example")
	req.Header.Set("Access-Control-Request-Method", "POST")
	headers := []string{"Authorization", "Idempotency-Key", "Content-Type", versioning.HeaderAPIVersion}
	req.Header.Set("Access-Control-Request-Headers", strings.Join(headers, ","))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusNoContent || response.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("unexpected preflight response: %d %v", response.Code, response.Header())
	}
	allowed := strings.Split(response.Header().Get("Access-Control-Allow-Headers"), ",")
	for _, header := range headers {
		if !slices.Contains(allowed, http.CanonicalHeaderKey(header)) {
			t.Errorf("missing CORS header %s", header)
		}
	}
}

func integrationTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("BANK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set BANK_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := "bank_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	query := u.Query()
	query.Set("search_path", schema)
	u.RawQuery = query.Encode()
	db, err := database.New(u.String())
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := db.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Exec("DROP SCHEMA " + schema + " CASCADE").Error; err != nil {
			t.Error(err)
		}
	})
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestRefreshRotation(t *testing.T) {
	db := integrationTestDB(t)
	secret := uuid.NewString()
	refresh := auth.NewJWTManager(secret, time.Hour, auth.TokenTypeRefresh)
	access := auth.NewJWTManager(secret, time.Minute*5, auth.TokenTypeAccess)
	router := newRouter(api.NewDependencies(db, refresh, access))
	account := models.Account{Username: "test"}
	if err := db.Create(&account).Error; err != nil {
		t.Fatal(err)
	}
	original, err := auth.IssueTokenPairForNewSession(db, refresh, access, account, "test")
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, token, key string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/auth/refresh", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		return response
	}
	check := func(response *httptest.ResponseRecorder, status int) {
		t.Helper()
		if response.Code != status {
			t.Fatalf("got status %d, want %d", response.Code, status)
		}
		if status == http.StatusOK && response.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("token response must be marked no-store")
		}
	}

	key := uuid.NewString()
	check(request("GET", original.RefreshToken, key), http.StatusNotFound)
	check(request("POST", original.AccessToken, key), http.StatusUnauthorized)
	check(request("POST", original.RefreshToken, ""), http.StatusBadRequest)
	check(request("POST", original.RefreshToken, "invalid"), http.StatusBadRequest)

	// Concurrent retries must all observe a single rotation.
	responses := make(chan *httptest.ResponseRecorder, 4)
	for range cap(responses) {
		go func() { responses <- request("POST", original.RefreshToken, key) }()
	}
	first := <-responses
	check(first, http.StatusOK)
	for range cap(responses) - 1 {
		response := <-responses
		check(response, http.StatusOK)
		if response.Body.String() != first.Body.String() {
			t.Fatal("concurrent responses differ")
		}
	}
	var next struct {
		Refresh string `json:"refresh_token"`
		Access  string `json:"access_token"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &next); err != nil {
		t.Fatal(err)
	}
	if next.Refresh == original.RefreshToken || next.Access == "" {
		t.Fatal("expected a rotated token pair")
	}
	check(request("POST", original.RefreshToken, uuid.NewString()), http.StatusUnauthorized)
	retry := request("POST", original.RefreshToken, `"`+key+`"`)
	check(retry, http.StatusOK)
	if retry.Body.String() != first.Body.String() {
		t.Fatal("retry changed the token pair")
	}

	nextKey := uuid.NewString()
	check(request("POST", next.Refresh, nextKey), http.StatusOK)
	check(request("POST", original.RefreshToken, key), http.StatusUnauthorized)
	check(request("POST", original.RefreshToken, nextKey), http.StatusUnauthorized)
}
