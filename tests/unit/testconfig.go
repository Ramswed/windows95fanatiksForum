package testing
import (
	"os"
	"testing"
)
type TestConfig struct {
	DatabasePath string
	Verbose      bool
	Parallel     bool
}
func GetTestConfig() *TestConfig {
	return &TestConfig{
		DatabasePath: getEnvOrDefault("TEST_DB_PATH", ""),
		Verbose:      getEnvOrDefault("TEST_VERBOSE", "false") == "true",
		Parallel:     getEnvOrDefault("TEST_PARALLEL", "true") == "true",
	}
}
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
func SetupTestEnvironment(t *testing.T) {
	os.Setenv("TEST_MODE", "true")
	os.Setenv("TEST_DB_PATH", t.TempDir())
	config := GetTestConfig()
	if config.Verbose {
		t.Log("Running tests in verbose mode")
	}
	if config.Parallel {
		t.Parallel()
	}
}
func CleanupTestEnvironment() {
	os.Unsetenv("TEST_MODE")
	os.Unsetenv("TEST_DB_PATH")
}
