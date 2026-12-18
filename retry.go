package mssql

import (
	"context"
	"fmt"
	"time"
)

const (
	DefaultConnectTimeout       = 15 * time.Second
	DefaultConnectRetries       = 12
	DefaultConnectRetryInterval = 10 * time.Second
)

// RetryConfig controls RetryConnect.
type RetryConfig struct {
	Timeout  time.Duration
	Retries  int
	Interval time.Duration
}

// ParseRetryConfig reads MSSQL_CONNECT_TIMEOUT, MSSQL_CONNECT_RETRIES and MSSQL_CONNECT_RETRY_INTERVAL.
func ParseRetryConfig(getenv func(string) string) (RetryConfig, error) {
	timeout, err := ParseDurationEnv(getenv, "MSSQL_CONNECT_TIMEOUT", DefaultConnectTimeout)
	if err != nil {
		return RetryConfig{}, err
	}
	if timeout <= 0 {
		return RetryConfig{}, fmt.Errorf("invalid MSSQL_CONNECT_TIMEOUT %q: must be a positive duration", getenv("MSSQL_CONNECT_TIMEOUT"))
	}
	retries, err := ParseNonNegativeIntEnv(getenv, "MSSQL_CONNECT_RETRIES", DefaultConnectRetries)
	if err != nil {
		return RetryConfig{}, err
	}
	interval, err := ParseDurationEnv(getenv, "MSSQL_CONNECT_RETRY_INTERVAL", DefaultConnectRetryInterval)
	if err != nil {
		return RetryConfig{}, err
	}
	return RetryConfig{Timeout: timeout, Retries: retries, Interval: interval}, nil
}

// RetryConnect calls attemptFn up to cfg.Retries+1 times, each with a cfg.Timeout deadline,
// sleeping cfg.Interval between failures. onRetry (optional) is invoked before each wait.
func RetryConnect(
	ctx context.Context,
	cfg RetryConfig,
	attemptFn func(context.Context) error,
	onRetry func(attempt, maxAttempts int, err error, wait time.Duration),
) error {
	maxAttempts := cfg.Retries + 1
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		attemptCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
		err := attemptFn(attemptCtx)
		cancel()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if attempt == maxAttempts {
			return fmt.Errorf("failed after %d attempt(s): %w", maxAttempts, err)
		}
		if onRetry != nil {
			onRetry(attempt, maxAttempts, err, cfg.Interval)
		}
		if cfg.Interval > 0 {
			timer := time.NewTimer(cfg.Interval)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	return nil
}
