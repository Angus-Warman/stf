package stf

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func EnvLoad() error {
	envFilePath := ".env"
	envBytes, err := os.ReadFile(envFilePath)

	if err != nil {
		return err
	}

	envVars := envParseFile(envBytes)

	for k, v := range envVars {
		os.Setenv(k, v)
	}

	return nil
}

func envParseFile(envBytes []byte) map[string]string {
	// Windows file noise
	envBytes = bytes.TrimPrefix(envBytes, []byte("\xEF\xBB\xBF"))

	out := make(map[string]string)

	envString := string(envBytes)
	envString = strings.ReplaceAll(envString, "\r\n", "\n")
	envString = strings.ReplaceAll(envString, "\r", "\n")

	for _, line := range strings.Split(envString, "\n") {
		line = strings.TrimSpace(line)

		// Skip blanks and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Allow "export FOO=bar"
		line = strings.TrimPrefix(line, "export ")

		// Split on the first '=' only
		key, val, found := strings.Cut(line, "=")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}

		out[key] = unquote(strings.TrimSpace(val))
	}

	return out
}

// unquote strips one pair of matching surrounding quotes, preserving
// whatever is inside them. Unmatched or interior quotes are left alone.
func unquote(v string) string {
	if len(v) >= 2 {
		first, last := v[0], v[len(v)-1]
		if (first == '"' || first == '\'') && first == last {
			return v[1 : len(v)-1]
		}
	}
	return v
}

func EnvString(key, defaultVal string) string {
	value, ok := os.LookupEnv(key)

	if ok {
		return value
	}

	return defaultVal
}

func EnvStringOrError(key string) (string, error) {
	value, ok := os.LookupEnv(key)

	if !ok {
		return "", fmt.Errorf("required env var %s is not set", key)
	}

	return value, nil
}

func EnvStringOrPanic(key string) string {
	value, ok := os.LookupEnv(key)

	if !ok {
		panic(fmt.Sprintf("required env var %s is not set", key))
	}

	return value
}

func EnvInt(key string, defaultVal int) int {
	raw, ok := os.LookupEnv(key)

	if !ok {
		return defaultVal
	}

	value, err := strconv.Atoi(raw)

	if err != nil {
		return defaultVal
	}

	return value
}

func EnvIntOrPanic(key string) int {
	raw, ok := os.LookupEnv(key)

	if !ok {
		panic(fmt.Errorf("env var %q not set", key))
	}

	value, err := strconv.Atoi(raw)

	if err != nil {
		panic(fmt.Errorf("could not parse %q as int", raw))
	}

	return value
}

func EnvFloat(key string, defaultVal float64) float64 {
	raw, ok := os.LookupEnv(key)

	if !ok {
		return defaultVal
	}

	value, err := strconv.ParseFloat(raw, 64)

	if err != nil {
		return defaultVal
	}

	return value
}

func EnvFloatOrPanic(key string) float64 {
	raw, ok := os.LookupEnv(key)

	if !ok {
		panic(fmt.Errorf("env var %q not set", key))
	}

	value, err := strconv.ParseFloat(raw, 64)

	if err != nil {
		panic(fmt.Errorf("could not parse %q as float", raw))
	}

	return value
}

// Default false
func EnvBool(key string) bool {
	value, ok := os.LookupEnv(key)

	if !ok {
		return false
	}

	b, err := strconv.ParseBool(value)

	if err != nil {
		return false
	}

	return b
}

// EnvBoolChecked returns (_, false) if the env var is not set,
// or cannot be parsed.
func EnvBoolChecked(key string) (bool, bool) {
	raw, ok := os.LookupEnv(key)

	if !ok {
		return false, false
	}

	value, err := strconv.ParseBool(raw)

	if err != nil {
		return false, false
	}

	return value, true
}
