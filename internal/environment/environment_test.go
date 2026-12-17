package environment

import "testing"

func setTestEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("BANK_HOST", "0.0.0.0")
	t.Setenv("BANK_PORT", "27462")
	t.Setenv("BANK_ADMIN_HOST", "127.0.0.1")
	t.Setenv("BANK_ADMIN_PORT", "27461")
	t.Setenv("BANK_DATABASE_URL", "postgres://localhost/bank")
	t.Setenv("BANK_JWT_SECRET", "test-secret")
	t.Setenv("BANK_ACCESS_JWT_TTL_SECONDS", "60")
	t.Setenv("BANK_REFRESH_JWT_TTL_SECONDS", "3600")
}

func TestHosts(t *testing.T) {
	setTestEnvironment(t)
	for _, test := range []struct {
		host, adminHost string
		err             error
	}{
		{"", "127.0.0.1", ErrHostRequired},
		{"  ", "127.0.0.1", ErrHostRequired},
		{"0.0.0.0", "", ErrAdminHostRequired},
		{"0.0.0.0", "  ", ErrAdminHostRequired},
		{"0.0.0.0", "127.0.0.1", nil},
		{"localhost", "::1", nil},
	} {
		t.Setenv("BANK_HOST", test.host)
		t.Setenv("BANK_ADMIN_HOST", test.adminHost)
		env, err := Load()
		if err != test.err {
			t.Errorf("hosts %q, %q: got %v, want %v", test.host, test.adminHost, err, test.err)
		} else if err == nil && (env.Host != test.host || env.AdminHost != test.adminHost) {
			t.Errorf("unexpected hosts %q, %q", env.Host, env.AdminHost)
		}
	}
}

func TestDatabaseURL(t *testing.T) {
	setTestEnvironment(t)
	for _, test := range []struct {
		value string
		err   error
	}{
		{"", ErrDatabaseURLRequired},
		{"  ", ErrDatabaseURLRequired},
		{"localhost/bank", ErrDatabaseURLInvalid},
		{"postgres://localhost/bank", nil},
	} {
		t.Setenv("BANK_DATABASE_URL", test.value)
		env, err := Load()
		if err != test.err || (err == nil && env.DatabaseURL != test.value) {
			t.Errorf("BANK_DATABASE_URL=%q: got %q, error %v", test.value, env.DatabaseURL, err)
		}
	}
}

func TestPorts(t *testing.T) {
	setTestEnvironment(t)
	for _, test := range []struct {
		key, value string
		port       int
		err        error
	}{
		{"BANK_PORT", "", 0, ErrPortRequired},
		{"BANK_PORT", "  ", 0, ErrPortRequired},
		{"BANK_PORT", "abc", 0, ErrPortInvalid},
		{"BANK_PORT", "0", 0, ErrPortInvalid},
		{"BANK_PORT", "-1", 0, ErrPortInvalid},
		{"BANK_PORT", "65536", 0, ErrPortInvalid},
		{"BANK_PORT", "27462", 27462, nil},
		{"BANK_PORT", "65535", 65535, nil},
		{"BANK_ADMIN_PORT", "", 0, ErrAdminPortRequired},
		{"BANK_ADMIN_PORT", "abc", 0, ErrAdminPortInvalid},
		{"BANK_ADMIN_PORT", "0", 0, ErrAdminPortInvalid},
		{"BANK_ADMIN_PORT", "-1", 0, ErrAdminPortInvalid},
		{"BANK_ADMIN_PORT", "65536", 0, ErrAdminPortInvalid},
		{"BANK_ADMIN_PORT", "27461", 27461, nil},
		{"BANK_ADMIN_PORT", "40001", 40001, nil},
	} {
		t.Run(test.key+"="+test.value, func(t *testing.T) {
			t.Setenv(test.key, test.value)
			env, err := Load()
			port := env.Port
			if test.key == "BANK_ADMIN_PORT" {
				port = env.AdminPort
			}
			if err != test.err || port != test.port {
				t.Errorf("got port %d, error %v, want port %d, error %v", port, err, test.port, test.err)
			}
		})
	}
}
