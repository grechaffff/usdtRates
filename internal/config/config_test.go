package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnvOrDefault(t *testing.T) {
	// Non-existent env var returns default.
	val := envOrDefault("TEST_NONEXISTENT_VAR_XYZ", "default_val")
	assert.Equal(t, "default_val", val)

	// Existing env var returns its value.
	os.Setenv("TEST_CONFIG_VAR", "custom_val")
	defer os.Unsetenv("TEST_CONFIG_VAR")

	val = envOrDefault("TEST_CONFIG_VAR", "default_val")
	assert.Equal(t, "custom_val", val)
}

func TestEnvOrDefaultInt(t *testing.T) {
	// Non-existent env var returns default int.
	val := envOrDefaultInt("TEST_NONEXISTENT_INT_XYZ", 42)
	assert.Equal(t, 42, val)

	// Valid integer env var.
	os.Setenv("TEST_INT_VAR", "100")
	defer os.Unsetenv("TEST_INT_VAR")

	val = envOrDefaultInt("TEST_INT_VAR", 42)
	assert.Equal(t, 100, val)

	// Invalid integer returns default.
	os.Setenv("TEST_INT_VAR_BAD", "not_a_number")
	defer os.Unsetenv("TEST_INT_VAR_BAD")

	val = envOrDefaultInt("TEST_INT_VAR_BAD", 42)
	assert.Equal(t, 42, val)
}

func TestConfig_DSN(t *testing.T) {
	cfg := &Config{
		DBUser:     "testuser",
		DBPassword: "testpass",
		DBHost:     "localhost",
		DBPort:     "5432",
		DBName:     "testdb",
		DBSSLMode:  "disable",
	}

	expected := "postgres://testuser:testpass@localhost:5432/testdb?sslmode=disable"
	assert.Equal(t, expected, cfg.DSN())
}
