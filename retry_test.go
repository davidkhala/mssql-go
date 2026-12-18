package mssql

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestParseRetryConfig(t *testing.T) {
	cfg, err := ParseRetryConfig(envFromMap(nil))
	if err != nil || cfg.Timeout != DefaultConnectTimeout || cfg.Retries != DefaultConnectRetries || cfg.Interval != DefaultConnectRetryInterval {
		t.Fatalf("unexpected defaults: %+v, %v", cfg, err)
	}
	if _, err := ParseRetryConfig(envFromMap(map[string]string{"MSSQL_CONNECT_TIMEOUT": "0"})); err == nil {
		t.Fatalf("expected error for zero timeout")
	}
}

func TestRetryConnect(t *testing.T) {
	calls := 0
	err := RetryConnect(context.Background(), RetryConfig{Timeout: time.Second, Retries: 2}, func(context.Context) error {
		calls++
		if calls < 3 {
			return errors.New("boom")
		}
		return nil
	}, nil)
	if err != nil || calls != 3 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}

	calls = 0
	err = RetryConnect(context.Background(), RetryConfig{Timeout: time.Second, Retries: 1}, func(context.Context) error {
		calls++
		return errors.New("boom")
	}, nil)
	if err == nil || calls != 2 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
