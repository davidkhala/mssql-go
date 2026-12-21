package secrets_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/davidkhala/mssql-go/secrets"
)

func TestDetectScheme(t *testing.T) {
	if s, target := secrets.DetectScheme("file:///path/to/file"); s != "file" || target != "/path/to/file" {
		t.Errorf("unexpected detect scheme result: %s, %s", s, target)
	}
	if s, target := secrets.DetectScheme("local/path"); s != "" || target != "local/path" {
		t.Errorf("unexpected detect scheme result: %s, %s", s, target)
	}
}

func TestFileProvider(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	// Plain text
	plainFile := filepath.Join(dir, "pass.txt")
	_ = os.WriteFile(plainFile, []byte("plain-pass\n"), 0600)

	// JSON credentials
	jsonFile := filepath.Join(dir, "cred.json")
	_ = os.WriteFile(jsonFile, []byte(`{"username":"admin","password":"secret"}`), 0600)

	p := secrets.NewFileProvider()

	res, err := p.GetSecret(ctx, plainFile)
	if err != nil || res.Password != "plain-pass" {
		t.Fatalf("unexpected plain text result: %+v, err: %v", res, err)
	}

	res, err = p.GetSecret(ctx, "file://"+jsonFile)
	if err != nil || res.Username != "admin" || res.Password != "secret" {
		t.Fatalf("unexpected JSON result: %+v, err: %v", res, err)
	}
}

func TestEnvProvider(t *testing.T) {
	ctx := context.Background()
	p := secrets.NewEnvProvider(func(k string) string {
		if k == "DB_CRED" {
			return `{"username":"sa","password":"pwd"}`
		}
		return ""
	})

	res, err := p.GetSecret(ctx, "env://DB_CRED")
	if err != nil || res.Username != "sa" || res.Password != "pwd" {
		t.Fatalf("unexpected env result: %+v, err: %v", res, err)
	}
}

func TestManager(t *testing.T) {
	ctx := context.Background()
	mgr := secrets.DefaultManager()

	t.Setenv("TEST_KEY", "mypass")
	res, err := mgr.Resolve(ctx, "env://TEST_KEY")
	if err != nil || res.Password != "mypass" {
		t.Fatalf("unexpected resolve result: %+v, err: %v", res, err)
	}

	if _, err := mgr.Resolve(ctx, "unsupported://foo"); err == nil {
		t.Fatal("expected error for unsupported scheme")
	}
}
