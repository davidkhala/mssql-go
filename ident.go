package mssql

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// QuoteIdent wraps ident in [brackets], escaping "]" as "]]".
func QuoteIdent(ident string) string {
	return "[" + strings.ReplaceAll(ident, "]", "]]") + "]"
}

// UnquoteIdent strips [brackets] or "double quotes" from ident and unescapes the contents.
func UnquoteIdent(ident string) string {
	s := strings.TrimSpace(ident)
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") && len(s) >= 2 {
		return strings.ReplaceAll(s[1:len(s)-1], "]]", "]")
	}
	if strings.HasPrefix(s, `"`) && strings.HasSuffix(s, `"`) && len(s) >= 2 {
		return strings.ReplaceAll(s[1:len(s)-1], `""`, `"`)
	}
	return s
}

// SplitDotParts splits a dotted multipart name on "." outside of [brackets] and "double quotes".
func SplitDotParts(raw string) ([]string, error) {
	var parts []string
	var cur strings.Builder
	inBrackets := false
	inQuotes := false

	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if inBrackets {
			cur.WriteByte(ch)
			if ch == ']' {
				if i+1 < len(raw) && raw[i+1] == ']' {
					cur.WriteByte(raw[i+1])
					i++
				} else {
					inBrackets = false
				}
			}
			continue
		}
		if inQuotes {
			cur.WriteByte(ch)
			if ch == '"' {
				if i+1 < len(raw) && raw[i+1] == '"' {
					cur.WriteByte(raw[i+1])
					i++
				} else {
					inQuotes = false
				}
			}
			continue
		}

		switch ch {
		case '[':
			inBrackets = true
			cur.WriteByte(ch)
		case '"':
			inQuotes = true
			cur.WriteByte(ch)
		case '.':
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(ch)
		}
	}
	if inBrackets || inQuotes {
		return nil, fmt.Errorf("unclosed quoted identifier in %q", raw)
	}
	parts = append(parts, cur.String())
	return parts, nil
}

// FormatIdentPart validates one identifier part and returns it bracket-quoted.
// name is used in error messages (e.g. an environment variable name).
func FormatIdentPart(raw, name string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "", fmt.Errorf("invalid %s %q: empty identifier", name, raw)
	}
	if strings.HasPrefix(p, "[") && strings.HasSuffix(p, "]") && len(p) >= 2 {
		inner := strings.ReplaceAll(p[1:len(p)-1], "]]", "]")
		if inner == "" {
			return "", fmt.Errorf("invalid %s %q: empty bracketed identifier", name, raw)
		}
		return QuoteIdent(inner), nil
	}
	if strings.HasPrefix(p, `"`) && strings.HasSuffix(p, `"`) && len(p) >= 2 {
		inner := strings.ReplaceAll(p[1:len(p)-1], `""`, `"`)
		if inner == "" {
			return "", fmt.Errorf("invalid %s %q: empty quoted identifier", name, raw)
		}
		return QuoteIdent(inner), nil
	}
	for _, r := range p {
		if unicode.IsSpace(r) {
			return "", fmt.Errorf("invalid %s %q: unquoted identifier cannot contain whitespace", name, raw)
		}
	}
	for _, bad := range []string{";", `'`, `"`, "[", "]", "--", "/*", "*/"} {
		if strings.Contains(p, bad) {
			return "", fmt.Errorf("invalid %s %q: disallowed token %q", name, raw, bad)
		}
	}
	return QuoteIdent(p), nil
}

// FormatTableRef validates TABLE, SCHEMA.TABLE or DATABASE.SCHEMA.TABLE and returns it bracket-quoted.
// name is used in error messages (e.g. an environment variable name).
func FormatTableRef(raw, name string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New(name + " cannot be empty")
	}
	parts, err := SplitDotParts(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid %s %q: %w", name, raw, err)
	}
	if len(parts) > 3 {
		return "", fmt.Errorf("invalid %s %q: expected TABLE, SCHEMA.TABLE, or DATABASE.SCHEMA.TABLE", name, raw)
	}

	quoted := make([]string, 0, len(parts))
	for _, part := range parts {
		q, err := FormatIdentPart(part, name)
		if err != nil {
			return "", err
		}
		quoted = append(quoted, q)
	}
	return strings.Join(quoted, "."), nil
}

// ParseTableParts splits a table reference into unquoted database, schema and table names.
// Missing leading parts are returned as empty strings.
func ParseTableParts(tableRef string) (dbName, schemaName, tableName string) {
	parts, err := SplitDotParts(tableRef)
	if err != nil {
		return "", "", UnquoteIdent(tableRef)
	}
	switch len(parts) {
	case 3:
		return UnquoteIdent(parts[0]), UnquoteIdent(parts[1]), UnquoteIdent(parts[2])
	case 2:
		return "", UnquoteIdent(parts[0]), UnquoteIdent(parts[1])
	default:
		return "", "", UnquoteIdent(parts[0])
	}
}

// CatalogPrefix returns "[db]." for a non-empty dbName, otherwise "".
func CatalogPrefix(dbName string) string {
	if dbName == "" {
		return ""
	}
	return QuoteIdent(dbName) + "."
}
