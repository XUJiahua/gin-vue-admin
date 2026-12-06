// Package dbopen owns database connection options that must survive pool recycling.
package dbopen

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"net/url"
	"strings"
)

// SQLite enables foreign keys in the DRIVER DSN, on every opened connection,
// including replacement connections. A one-time PRAGMA on a pooled handle is insufficient.
func SQLite(dsn string) gorm.Dialector {
	parts := strings.SplitN(dsn, "?", 2)
	q := url.Values{}
	if len(parts) == 2 {
		parsed, err := url.ParseQuery(parts[1])
		if err == nil {
			q = parsed
		}
	}
	pragmas := []string{}
	for _, p := range q["_pragma"] {
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(p)), "foreign_keys") {
			pragmas = append(pragmas, p)
		}
	}
	q["_pragma"] = append(pragmas, "foreign_keys(1)")
	return sqlite.Open(parts[0] + "?" + q.Encode())
}
