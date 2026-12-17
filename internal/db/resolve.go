package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

var resolvableTables = map[string]struct{}{
	"action_items":      {},
	"agenda_items":      {},
	"goals":             {},
	"growth_dimensions": {},
	"initiatives":       {},
	"notes":             {},
}

func resolveIDByPrefix(ctx context.Context, conn *sql.DB, table string, prefix string) (string, error) {
	if _, ok := resolvableTables[table]; !ok {
		return "", fmt.Errorf("resolve id: unsupported table %q", table)
	}

	trimmedPrefix := strings.TrimSpace(prefix)
	if trimmedPrefix == "" {
		return "", fmt.Errorf("id prefix is required")
	}

	query := fmt.Sprintf(
		"SELECT id FROM %s WHERE id LIKE ? ORDER BY id LIMIT 6",
		table,
	)
	rows, err := conn.QueryContext(ctx, query, trimmedPrefix+"%")
	if err != nil {
		return "", fmt.Errorf("resolve id prefix for %s: %w", table, err)
	}
	defer func() { _ = rows.Close() }()

	var matches []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return "", fmt.Errorf("resolve id prefix scan for %s: %w", table, err)
		}
		matches = append(matches, id)
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("resolve id prefix rows for %s: %w", table, err)
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("%s id prefix %q not found", table, trimmedPrefix)
	case 1:
		return matches[0], nil
	default:
		return "", fmt.Errorf("%s id prefix %q is ambiguous: %s", table, trimmedPrefix, strings.Join(matches, ", "))
	}
}
