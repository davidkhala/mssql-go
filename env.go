package mssql

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ParsePositiveIntEnv reads key via getenv and requires a positive integer. Returns def when unset.
func ParsePositiveIntEnv(getenv func(string) string, key string, def int) (int, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("invalid %s %q: must be a positive integer", key, raw)
	}
	return v, nil
}

// ParseNonNegativeIntEnv reads key via getenv and requires an integer >= 0. Returns def when unset.
func ParseNonNegativeIntEnv(getenv func(string) string, key string, def int) (int, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("invalid %s %q: must be a non-negative integer", key, raw)
	}
	return v, nil
}

// ParseDurationEnv reads key via getenv and requires a non-negative duration. Returns def when unset.
func ParseDurationEnv(getenv func(string) string, key string, def time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return def, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("invalid %s %q: must be a non-negative duration (e.g. 0, 30s, 1m)", key, raw)
	}
	return d, nil
}

// ParseBoolEnv reads key via getenv as a boolean (1/true/yes/on, 0/false/no/off). Returns def when unset.
func ParseBoolEnv(getenv func(string) string, key string, def bool) (bool, error) {
	raw := strings.ToLower(strings.TrimSpace(getenv(key)))
	if raw == "" {
		return def, nil
	}
	switch raw {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("invalid %s %q: must be true/false or 1/0", key, raw)
	}
}
