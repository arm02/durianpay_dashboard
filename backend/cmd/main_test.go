package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
		setEnv       bool
	}{
		{
			name:         "should return environment variable when set",
			key:          "TEST_KEY",
			defaultValue: "default",
			envValue:     "from_env",
			expected:     "from_env",
			setEnv:       true,
		},
		{
			name:         "should return default value when env var not set",
			key:          "NON_EXISTENT_KEY",
			defaultValue: "default_value",
			expected:     "default_value",
			setEnv:       false,
		},
		{
			name:         "should return default value when env var is empty",
			key:          "EMPTY_KEY",
			defaultValue: "default_empty",
			envValue:     "",
			expected:     "default_empty",
			setEnv:       true,
		},
		{
			name:         "should handle empty default value",
			key:          "TEST_EMPTY_DEFAULT",
			defaultValue: "",
			envValue:     "env_value",
			expected:     "env_value",
			setEnv:       true,
		},
		{
			name:         "should return empty string when both env and default are empty",
			key:          "EMPTY_BOTH",
			defaultValue: "",
			expected:     "",
			setEnv:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalValue := os.Getenv(tt.key)
			defer func() {
				if originalValue != "" {
					os.Setenv(tt.key, originalValue)
				} else {
					os.Unsetenv(tt.key)
				}
			}()
			if tt.setEnv {
				os.Setenv(tt.key, tt.envValue)
			} else {
				os.Unsetenv(tt.key)
			}
			result := getEnv(tt.key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnv_RealWorldScenarios(t *testing.T) {
	t.Run("JWT_SECRET environment variable", func(t *testing.T) {
		// Clean up
		originalJWT := os.Getenv("JWT_SECRET")
		defer func() {
			if originalJWT != "" {
				os.Setenv("JWT_SECRET", originalJWT)
			} else {
				os.Unsetenv("JWT_SECRET")
			}
		}()
		os.Setenv("JWT_SECRET", "test-jwt-secret")
		result := getEnv("JWT_SECRET", "your-secret-key-change-in-production")
		assert.Equal(t, "test-jwt-secret", result)
		os.Unsetenv("JWT_SECRET")
		result = getEnv("JWT_SECRET", "your-secret-key-change-in-production")
		assert.Equal(t, "your-secret-key-change-in-production", result)
	})

	t.Run("PORT environment variable", func(t *testing.T) {
		originalPort := os.Getenv("PORT")
		defer func() {
			if originalPort != "" {
				os.Setenv("PORT", originalPort)
			} else {
				os.Unsetenv("PORT")
			}
		}()
		os.Setenv("PORT", "9090")
		result := getEnv("PORT", "8080")
		assert.Equal(t, "9090", result)

		os.Unsetenv("PORT")
		result = getEnv("PORT", "8080")
		assert.Equal(t, "8080", result)
	})
}

func TestGetEnv_EdgeCases(t *testing.T) {
	t.Run("should handle special characters in env value", func(t *testing.T) {
		key := "SPECIAL_CHARS_TEST"
		specialValue := "!@#$%^&*()_+-={}[]|\\:;\"'<>?,./"

		originalValue := os.Getenv(key)
		defer func() {
			if originalValue != "" {
				os.Setenv(key, originalValue)
			} else {
				os.Unsetenv(key)
			}
		}()

		os.Setenv(key, specialValue)
		result := getEnv(key, "default")
		assert.Equal(t, specialValue, result)
	})

	t.Run("should handle unicode characters", func(t *testing.T) {
		key := "UNICODE_TEST"
		unicodeValue := "测试值🚀"

		originalValue := os.Getenv(key)
		defer func() {
			if originalValue != "" {
				os.Setenv(key, originalValue)
			} else {
				os.Unsetenv(key)
			}
		}()

		os.Setenv(key, unicodeValue)
		result := getEnv(key, "default")
		assert.Equal(t, unicodeValue, result)
	})

	t.Run("should handle very long values", func(t *testing.T) {
		key := "LONG_VALUE_TEST"
		longValue := string(make([]byte, 1000))
		for i := range longValue {
			longValue = longValue[:i] + "x" + longValue[i+1:]
		}

		originalValue := os.Getenv(key)
		defer func() {
			if originalValue != "" {
				os.Setenv(key, originalValue)
			} else {
				os.Unsetenv(key)
			}
		}()

		os.Setenv(key, longValue)
		result := getEnv(key, "default")
		assert.Equal(t, longValue, result)
	})
}
