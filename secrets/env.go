package secrets

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// EnvProvider resolves secrets from environment variables.
type EnvProvider struct {
	getenv func(string) string
}

// NewEnvProvider creates a new EnvProvider with optional custom getenv function.
func NewEnvProvider(getenv ...func(string) string) *EnvProvider {
	fn := os.Getenv
	if len(getenv) > 0 && getenv[0] != nil {
		fn = getenv[0]
	}
	return &EnvProvider{getenv: fn}
}

// Scheme returns "env".
func (p *EnvProvider) Scheme() string {
	return "env"
}

// GetSecret reads credentials from an environment variable referenced by ref (e.g. env://DB_SECRET or DB_SECRET).
func (p *EnvProvider) GetSecret(_ context.Context, ref string) (SecretResult, error) {
	varName := ref
	if _, target := DetectScheme(ref); target != "" && strings.HasPrefix(strings.ToLower(ref), "env://") {
		varName = target
	}
	varName = strings.TrimSpace(varName)
	if varName == "" {
		return SecretResult{}, fmt.Errorf("empty environment variable name")
	}

	val := p.getenv(varName)
	if val == "" {
		return SecretResult{}, fmt.Errorf("environment variable %q is not set or empty", varName)
	}

	var raw map[string]any
	if err := json.Unmarshal([]byte(val), &raw); err == nil {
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

	return SecretResult{
		Password: val,
		Raw:      map[string]any{"value": val},
	}, nil
}
