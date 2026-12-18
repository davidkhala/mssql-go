package mssql

import (
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	_ "github.com/microsoft/go-mssqldb"
)

const (
	MinPacketSize          = 512
	MaxEncryptedPacketSize = 16383
	MaxPacketSize          = 32767
	DefaultPacketSize      = 16383
	DefaultAppName         = "mssql-go"
)

// ConnConfig describes how to reach a SQL Server. When DSN is set it takes precedence over the discrete fields.
type ConnConfig struct {
	DSN                string
	User               string
	Password           string
	Host               string
	Port               int
	Instance           string
	Database           string
	ReadOnly           bool
	AppName            string
	PacketSize         int
	PacketSizeExplicit bool
}

// ParseConnConfig builds a ConnConfig from MSSQL_* variables read through getenv:
// MSSQL_DSN, MSSQL_HOST, MSSQL_PORT, MSSQL_INSTANCE, MSSQL_USER, MSSQL_PASSWORD, MSSQL_DATABASE,
// MSSQL_READONLY, MSSQL_APP_NAME and MSSQL_PACKET_SIZE. defaultAppName is used when MSSQL_APP_NAME is unset
// (DefaultAppName when empty).
func ParseConnConfig(getenv func(string) string, defaultAppName string) (ConnConfig, error) {
	if defaultAppName == "" {
		defaultAppName = DefaultAppName
	}
	rawPacketSize := strings.TrimSpace(getenv("MSSQL_PACKET_SIZE"))
	packetSize, err := ParsePositiveIntEnv(getenv, "MSSQL_PACKET_SIZE", DefaultPacketSize)
	if err != nil {
		return ConnConfig{}, err
	}
	if packetSize < MinPacketSize || packetSize > MaxPacketSize {
		return ConnConfig{}, fmt.Errorf("invalid MSSQL_PACKET_SIZE %d: must be between %d and %d", packetSize, MinPacketSize, MaxPacketSize)
	}

	readOnly, err := ParseBoolEnv(getenv, "MSSQL_READONLY", false)
	if err != nil {
		return ConnConfig{}, err
	}

	appName := strings.TrimSpace(getenv("MSSQL_APP_NAME"))
	if appName == "" {
		appName = defaultAppName
	}

	cfg := ConnConfig{
		ReadOnly:           readOnly,
		AppName:            appName,
		PacketSize:         packetSize,
		PacketSizeExplicit: rawPacketSize != "",
	}

	if dsn := strings.TrimSpace(getenv("MSSQL_DSN")); dsn != "" {
		cfg.DSN = dsn
		return cfg, nil
	}

	user := strings.TrimSpace(getenv("MSSQL_USER"))
	password := getenv("MSSQL_PASSWORD")
	host := strings.TrimSpace(getenv("MSSQL_HOST"))
	if host == "" {
		host = "localhost"
	}
	instance := strings.TrimSpace(getenv("MSSQL_INSTANCE"))
	database := strings.TrimSpace(getenv("MSSQL_DATABASE"))

	portStr := strings.TrimSpace(getenv("MSSQL_PORT"))
	var port int
	if portStr == "" {
		if instance == "" {
			port = 1433
		}
	} else {
		p, err := strconv.Atoi(portStr)
		if err != nil || p < 1 || p > 65535 {
			return ConnConfig{}, fmt.Errorf("invalid MSSQL_PORT %q: must be an integer between 1 and 65535", portStr)
		}
		port = p
	}

	var missing []string
	if user == "" {
		missing = append(missing, "MSSQL_USER")
	}
	if password == "" {
		missing = append(missing, "MSSQL_PASSWORD")
	}
	if len(missing) > 0 {
		return ConnConfig{}, fmt.Errorf("missing required environment variables: %s (or set MSSQL_DSN)", strings.Join(missing, ", "))
	}

	cfg.User = user
	cfg.Password = password
	cfg.Host = host
	cfg.Port = port
	cfg.Instance = instance
	cfg.Database = database
	return cfg, nil
}

func isEncryptExplicitlyEnabled(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "mandatory", "strict", "yes", "1", "t":
		return true
	default:
		return false
	}
}

func hasQueryKeyFold(q url.Values, target string) bool {
	for k := range q {
		if strings.EqualFold(k, target) {
			return true
		}
	}
	return false
}

func getQueryKeyFold(q url.Values, target string) string {
	for k, vals := range q {
		if strings.EqualFold(k, target) && len(vals) > 0 {
			return vals[0]
		}
	}
	return ""
}

func setQueryKeyFold(q url.Values, key, val string) {
	for k := range q {
		if strings.EqualFold(k, key) {
			q.Del(k)
		}
	}
	q.Set(key, val)
}

// BuildDSN returns a go-mssqldb connection string for cfg.
// A non-URL DSN (ADO/ODBC style) is returned untouched; a sqlserver:// URL DSN gets packet size,
// app name and TrustServerCertificate injected when absent.
func BuildDSN(cfg ConnConfig) (string, error) {
	if cfg.PacketSize < MinPacketSize || cfg.PacketSize > MaxPacketSize {
		return "", fmt.Errorf("invalid MSSQL_PACKET_SIZE %d: must be between %d and %d", cfg.PacketSize, MinPacketSize, MaxPacketSize)
	}

	if cfg.DSN != "" {
		if !strings.HasPrefix(strings.ToLower(cfg.DSN), "sqlserver://") {
			return cfg.DSN, nil
		}
		u, err := url.Parse(cfg.DSN)
		if err != nil {
			return "", fmt.Errorf("invalid MSSQL_DSN: %w", err)
		}
		q := u.Query()

		effEncrypt := getQueryKeyFold(q, "encrypt")

		effPacketSize := cfg.PacketSize
		if !cfg.PacketSizeExplicit && hasQueryKeyFold(q, "packet size") {
			rawPS := strings.TrimSpace(getQueryKeyFold(q, "packet size"))
			if rawPS != "" {
				parsedPS, err := strconv.Atoi(rawPS)
				if err != nil || parsedPS < MinPacketSize || parsedPS > MaxPacketSize {
					return "", fmt.Errorf("invalid packet size %q in MSSQL_DSN: must be between %d and %d", rawPS, MinPacketSize, MaxPacketSize)
				}
				effPacketSize = parsedPS
			}
		}

		if isEncryptExplicitlyEnabled(effEncrypt) && effPacketSize > MaxEncryptedPacketSize {
			return "", fmt.Errorf("invalid packet size %d with encrypt=%q: SQL Server TLS enforces a maximum packet size of %d", effPacketSize, effEncrypt, MaxEncryptedPacketSize)
		}

		if cfg.PacketSizeExplicit || !hasQueryKeyFold(q, "packet size") {
			setQueryKeyFold(q, "packet size", strconv.Itoa(cfg.PacketSize))
		}
		if cfg.AppName != "" && !hasQueryKeyFold(q, "app name") {
			setQueryKeyFold(q, "app name", cfg.AppName)
		}
		if !hasQueryKeyFold(q, "TrustServerCertificate") {
			setQueryKeyFold(q, "TrustServerCertificate", "true")
		}

		u.RawQuery = q.Encode()
		return u.String(), nil
	}

	host := cfg.Host
	if cfg.Port > 0 {
		host = net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	}

	q := url.Values{}
	q.Set("packet size", strconv.Itoa(cfg.PacketSize))
	if cfg.AppName != "" {
		q.Set("app name", cfg.AppName)
	}
	if cfg.Database != "" {
		q.Set("database", cfg.Database)
	}
	q.Set("TrustServerCertificate", "true")
	if cfg.ReadOnly {
		q.Set("applicationintent", "ReadOnly")
	}

	u := url.URL{
		Scheme:   "sqlserver",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     host,
		RawQuery: q.Encode(),
	}
	if cfg.Instance != "" {
		u.Path = "/" + cfg.Instance
	}
	return u.String(), nil
}

// Open builds the DSN for cfg and opens a *sql.DB using the "sqlserver" driver.
func Open(cfg ConnConfig) (*sql.DB, error) {
	dsn, err := BuildDSN(cfg)
	if err != nil {
		return nil, err
	}
	return sql.Open("sqlserver", dsn)
}
