package assistant

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// ReadCookies reads cookies from the Chrome user data directory.
// domain supports exact match and wildcards: "api.baidu.com", "*.baidu.com".
func ReadCookies(userDataDir string, domain string) ([]StorageEntry, error) {
	dbPath := filepath.Join(userDataDir, "Default", "Cookies")

	// Try opening directly; if locked (Chrome running), copy to temp.
	workPath, cleanup, err := prepareCookieDB(dbPath)
	if err != nil {
		return nil, fmt.Errorf("read cookies: %w", err)
	}
	if cleanup != nil {
		defer cleanup()
	}

	db, err := sql.Open("sqlite", workPath)
	if err != nil {
		return nil, fmt.Errorf("read cookies: open db: %w", err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT host_key, name, value, encrypted_value FROM cookies")
	if err != nil {
		return nil, fmt.Errorf("read cookies: query: %w", err)
	}
	defer rows.Close()

	var entries []StorageEntry
	var scanErrors int
	for rows.Next() {
		var hostKey, name, value string
		var encryptedValue []byte
		if err := rows.Scan(&hostKey, &name, &value, &encryptedValue); err != nil {
			scanErrors++
			continue
		}

		if !MatchDomain(hostKey, domain) {
			continue
		}

		val := value
		if val == "" && len(encryptedValue) > 0 {
			val = "<encrypted>"
		}

		entries = append(entries, StorageEntry{
			Domain: hostKey,
			Key:    name,
			Value:  val,
			Type:   "cookie",
		})
	}
	if err := rows.Err(); err != nil {
		return entries, fmt.Errorf("read cookies: iteration: %w", err)
	}
	if scanErrors > 0 {
		return entries, fmt.Errorf("read cookies: %d rows failed to scan", scanErrors)
	}
	return entries, nil
}

// prepareCookieDB returns a readable path to the Cookies SQLite database.
// If the file is locked by Chrome, it copies to a temp file.
func prepareCookieDB(dbPath string) (workPath string, cleanup func(), err error) {
	if _, err := os.Stat(dbPath); err != nil {
		return "", nil, fmt.Errorf("file not found: %s", dbPath)
	}

	// Try opening directly first.
	db, err := sql.Open("sqlite", dbPath)
	if err == nil {
		// Quick test query.
		if _, err := db.Exec("SELECT 1 FROM cookies LIMIT 1"); err == nil {
			db.Close()
			return dbPath, nil, nil
		}
		db.Close()
	}

	// File is locked — copy to temp.
	tmpFile, err := os.CreateTemp("", "cdpgo-cookies-*.db")
	if err != nil {
		return "", nil, fmt.Errorf("create temp: %w", err)
	}
	tmpPath := tmpFile.Name()

	src, err := os.Open(dbPath)
	if err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return "", nil, fmt.Errorf("open source: %w", err)
	}
	defer src.Close()

	if _, err := io.Copy(tmpFile, src); err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return "", nil, fmt.Errorf("copy db: %w", err)
	}
	tmpFile.Close()

	return tmpPath, func() { os.Remove(tmpPath) }, nil
}
