package mssql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// ResolveCurrentSchema returns SCHEMA_NAME() for the session, falling back to "dbo".
func ResolveCurrentSchema(ctx context.Context, db *sql.DB) (string, error) {
	var schema sql.NullString
	if err := db.QueryRowContext(ctx, "SELECT SCHEMA_NAME()").Scan(&schema); err != nil {
		return "", err
	}
	s := strings.TrimSpace(schema.String)
	if s == "" {
		return "dbo", nil
	}
	return s, nil
}

// QueryUserConnectionsLimit returns the configured 'user connections' value, or 0 when unlimited.
func QueryUserConnectionsLimit(ctx context.Context, db *sql.DB) (int, error) {
	qCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	var limit sql.NullInt64
	err := db.QueryRowContext(qCtx, "SELECT CAST(value_in_use AS INT) FROM sys.configurations WHERE name = N'user connections'").Scan(&limit)
	if err != nil {
		return 0, err
	}
	if !limit.Valid || limit.Int64 <= 0 {
		return 0, nil
	}
	return int(limit.Int64), nil
}

// ResolveNonLobColumns returns a comma-separated, bracket-quoted column list for tableRef that
// excludes MAX types, text, ntext, image and xml columns, plus the number of skipped columns.
// dbName optionally selects the catalog holding tableRef.
func ResolveNonLobColumns(ctx context.Context, db *sql.DB, dbName, tableRef string) (string, int, error) {
	prefix := CatalogPrefix(dbName)
	query := fmt.Sprintf(`
SELECT c.name, ty.name, c.max_length
FROM %ssys.columns c
JOIN %ssys.types ty ON ty.user_type_id = c.system_type_id
WHERE c.object_id = OBJECT_ID(@p1)
ORDER BY c.column_id`, prefix, prefix)

	rows, err := db.QueryContext(ctx, query, tableRef)
	if err != nil {
		return "", 0, err
	}
	defer rows.Close()

	var cols []string
	var skipped int
	for rows.Next() {
		var colName, typeName string
		var maxLength int16
		if err := rows.Scan(&colName, &typeName, &maxLength); err != nil {
			return "", 0, err
		}
		if maxLength < 0 {
			skipped++
			continue
		}
		switch strings.ToLower(strings.TrimSpace(typeName)) {
		case "text", "ntext", "image", "xml":
			skipped++
		default:
			cols = append(cols, QuoteIdent(colName))
		}
	}
	if err := rows.Err(); err != nil {
		return "", 0, err
	}
	if len(cols) == 0 {
		return "", skipped, fmt.Errorf("table %s has no non-LOB columns", tableRef)
	}
	return strings.Join(cols, ", "), skipped, nil
}
