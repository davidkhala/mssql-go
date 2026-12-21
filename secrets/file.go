package secrets

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
)

// FileProvider resolves secrets stored in local files.
type FileProvider struct{}

// NewFileProvider creates a new FileProvider.
func NewFileProvider() *FileProvider {
	return &FileProvider{}
}

// Scheme returns "file".
func (p *FileProvider) Scheme() string {
	return "file"
}

// ParseFilePath converts a file URI (e.g. file:///path, file://./path) or plain path into a local filesystem path.
func ParseFilePath(ref string) (string, error) {
	if strings.HasPrefix(strings.ToLower(ref), "file://") {
		u, err := url.Parse(ref)
		if err != nil {
			return "", fmt.Errorf("invalid file URI %q: %w", ref, err)
		}

		path := u.Path
		if u.Host != "" && u.Host != "localhost" {
			path = u.Host + path
		}

		// Handle Windows file:///C:/path -> /C:/path to C:/path
		if len(path) >= 3 && path[0] == '/' && path[2] == ':' {
			path = path[1:]
		}
		return path, nil
	}
	return ref, nil
}

// GetSecret reads and parses secret from a file.
// If the file contains valid JSON, username and password fields are extracted.
// Otherwise, the file content is treated as a plain password/secret.
func (p *FileProvider) GetSecret(_ context.Context, ref string) (SecretResult, error) {
	filePath, err := ParseFilePath(ref)
	if err != nil {
		return SecretResult{}, err
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return SecretResult{}, fmt.Errorf("failed to read secret file %q: %w", filePath, err)
	}

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err == nil {
		res := SecretResult{Raw: raw}
		if u, ok := raw["username"].(string); ok {
			res.Username = u
		} else if u, ok := raw["user"].(string); ok {
			res.Username = u
		}

		if pwd, ok := raw["password"].(string); ok {
			res.Password = pwd
		} else if pwd, ok := raw["pass"].(string); ok {
			res.Password = pwd
		} else if pwd, ok := raw["secret"].(string); ok {
			res.Password = pwd
		} else if pwd, ok := raw["value"].(string); ok {
			res.Password = pwd
		}
		return res, nil
	}

	val := strings.TrimRight(string(data), "\r\n")
	return SecretResult{
		Password: val,
		Raw:      map[string]any{"value": val},
	}, nil
}
