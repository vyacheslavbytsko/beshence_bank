package main

import (
	"bank/internal/admin"
	"bank/internal/api"
	"bank/internal/auth"
	"bank/internal/database/models"
	"bank/internal/settings"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAdminAccess(t *testing.T) {
	panel := admin.NewHandler(nil)
	for _, method := range []string{"GET", "PUT"} {
		for _, header := range []string{"", "Bearer invalid"} {
			req := httptest.NewRequest(method, "/registration", strings.NewReader("[]"))
			req.Header.Set("Authorization", header)
			response := httptest.NewRecorder()
			panel.ServeHTTP(response, req)
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("%s returned %d without valid credentials", method, response.Code)
			}
		}
	}
	public := newRouter(&api.Dependencies{})
	for _, path := range []string{"/registration", "/api/registration", "/admin"} {
		response := httptest.NewRecorder()
		public.ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		if response.Code != http.StatusNotFound {
			t.Fatalf("unexpected public route: %s", path)
		}
	}
}

func TestAdminCredentials(t *testing.T) {
	db := integrationTestDB(t)
	panel := admin.NewHandler(db)
	initCredentials := func() {
		t.Helper()
		if err := settings.InitAdminCredentials(db); err != nil {
			t.Fatal(err)
		}
	}
	check := func(username, password string, status int) {
		t.Helper()
		req := httptest.NewRequest("GET", "/registration", nil)
		req.SetBasicAuth(username, password)
		res := httptest.NewRecorder()
		panel.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("admin sign-in: got %d, want %d", res.Code, status)
		}
	}
	initCredentials()
	check("admin", "admin", 200)
	check("other", "admin", 401)
	check("admin", "wrong", 401)

	var hash models.Setting
	if err := db.First(&hash, "key = ?", settings.SettingAdminPasswordHash).Error; err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash.Value, "$argon2id$") {
		t.Fatal("expected an Argon2id password hash")
	}
	customHash, err := auth.HashPassword("other:password")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&hash).Update("value", customHash).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(&models.Setting{}, "key = ?", settings.SettingAdminUsername).Error; err != nil {
		t.Fatal(err)
	}
	check("admin", "admin", 500)
	initCredentials()
	check("admin", "other:password", 200)
	if err := db.Model(&models.Setting{}).Where("key = ?", settings.SettingAdminUsername).Update("value", "owner").Error; err != nil {
		t.Fatal(err)
	}
	initCredentials()
	check("admin", "admin", 401)
	check("owner", "other:password", 200)
}

func TestRegistrationMethods(t *testing.T) {
	db := integrationTestDB(t)
	secret := uuid.NewString()
	refresh := auth.NewJWTManager(secret, time.Hour, auth.TokenTypeRefresh)
	access := auth.NewJWTManager(secret, time.Minute*5, auth.TokenTypeAccess)
	public := newRouter(api.NewDependencies(db, refresh, access))
	if err := settings.InitAdminCredentials(db); err != nil {
		t.Fatal(err)
	}
	panel := admin.NewHandler(db)

	request := func(h http.Handler, method, path, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if path == "/registration" {
			req.SetBasicAuth("admin", "admin")
		}
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s: got %d, want %d", method, path, res.Code, status)
		}
		return res.Body.String()
	}
	const password = `["usernameAndPassword"]`
	checkMethods := func(want string) {
		t.Helper()
		var ping struct {
			Auth map[string]struct{ Methods json.RawMessage }
		}
		body := request(public, "GET", "/api/ping", "", 200)
		if err := json.Unmarshal([]byte(body), &ping); err != nil {
			t.Fatal(err)
		}
		if string(ping.Auth["register"].Methods) != want || string(ping.Auth["login"].Methods) != password {
			t.Fatalf("unexpected auth methods: %v", ping.Auth)
		}
		var panelState struct {
			Available []settings.RegistrationMethod
			Enabled   json.RawMessage
		}
		body = request(panel, "GET", "/registration", "", 200)
		if err := json.Unmarshal([]byte(body), &panelState); err != nil {
			t.Fatal(err)
		}
		if string(panelState.Enabled) != want || len(panelState.Available) == 0 {
			t.Fatalf("unexpected panel state: %s", body)
		}
	}
	const first = `{"username":"first","password":"testing123"}`
	const second = `{"username":"second","password":"testing123"}`
	checkMethods(password)
	request(public, "POST", "/api/auth/register", first, 201)
	request(panel, "PUT", "/registration", "[]", 204)
	for _, invalid := range []string{"", "null", "[] []", `["unsupported"]`, `["usernameAndPassword","usernameAndPassword"]`} {
		request(panel, "PUT", "/registration", invalid, 400)
	}
	panel = admin.NewHandler(db)
	checkMethods("[]")
	request(public, "POST", "/api/auth/register", second, 403)
	request(public, "POST", "/api/auth/login", first, 200)
	request(panel, "PUT", "/registration", password, 204)
	checkMethods(password)
	request(public, "POST", "/api/auth/register", second, 201)

	if err := db.Model(&models.Setting{}).Where("key = ?", settings.SettingRegistrationMethods).Update("value", "null").Error; err != nil {
		t.Fatal(err)
	}
	request(public, "POST", "/api/auth/register", first, 500)
}
