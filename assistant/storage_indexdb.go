package assistant

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/opt"
)

// ReadIndexedDB reads IndexedDB entries from the Chrome user data directory.
// Due to Chrome's complex internal format, this extracts raw key/value pairs.
// Binary values are base64-encoded.
func ReadIndexedDB(userDataDir string, domain string) ([]StorageEntry, error) {
	idbDir := filepath.Join(userDataDir, "Default", "IndexedDB")

	if _, err := os.Stat(idbDir); err != nil {
		return nil, fmt.Errorf("read indexedDB: dir not found: %s", idbDir)
	}

	dirEntries, err := os.ReadDir(idbDir)
	if err != nil {
		return nil, fmt.Errorf("read indexedDB: read dir: %w", err)
	}

	var all []StorageEntry
	var readErrors []string
	for _, de := range dirEntries {
		if !de.IsDir() || !strings.HasSuffix(de.Name(), ".indexeddb.leveldb") {
			continue
		}

		origin := parseIndexedDBOrigin(de.Name())
		host := extractHost(origin)
		if !MatchDomain(host, domain) {
			continue
		}

		dbDir := filepath.Join(idbDir, de.Name())
		entries, err := readIndexedDBLevelDB(dbDir, host)
		if err != nil {
			readErrors = append(readErrors, fmt.Sprintf("%s: %v", de.Name(), err))
			continue
		}
		all = append(all, entries...)
	}
	if len(all) == 0 && len(readErrors) > 0 {
		return nil, fmt.Errorf("read indexedDB: all databases failed: %s", strings.Join(readErrors, "; "))
	}
	return all, nil
}

// parseIndexedDBOrigin extracts origin from dir name like "https_example.com_0.indexeddb.leveldb".
// Format: scheme_host_port where port is always the last _-separated segment.
func parseIndexedDBOrigin(dirName string) string {
	name := strings.TrimSuffix(dirName, ".indexeddb.leveldb")

	// Find the last underscore — that separates the port.
	lastUnderscore := strings.LastIndex(name, "_")
	if lastUnderscore < 0 {
		return name
	}
	schemeHost := name[:lastUnderscore] // "https_example.com" or "https_my_host.com"

	// Find the first underscore — that separates the scheme.
	firstUnderscore := strings.Index(schemeHost, "_")
	if firstUnderscore < 0 {
		return name
	}
	scheme := schemeHost[:firstUnderscore]
	host := schemeHost[firstUnderscore+1:]

	return scheme + "://" + host
}

func readIndexedDBLevelDB(dbDir string, host string) ([]StorageEntry, error) {
	// Copy to temp to avoid locks.
	tmpDir, err := copyDir(dbDir)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	db, err := leveldb.OpenFile(tmpDir, &opt.Options{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer db.Close()

	var entries []StorageEntry
	iter := db.NewIterator(nil, nil)
	defer iter.Release()

	for iter.Next() {
		key := iter.Key()
		value := iter.Value()

		// Skip internal/metadata keys (very short or binary).
		if len(key) < 4 {
			continue
		}

		keyStr := safeString(key)
		valStr := safeString(value)

		entries = append(entries, StorageEntry{
			Domain: host,
			Key:    keyStr,
			Value:  valStr,
			Type:   "indexedDB",
		})
	}
	return entries, nil
}

// safeString returns a UTF-8 string if possible, otherwise base64.
func safeString(data []byte) string {
	if utf8.Valid(data) {
		s := string(data)
		if isPrintable(s) {
			return s
		}
	}
	return base64.StdEncoding.EncodeToString(data)
}

func isPrintable(s string) bool {
	for _, r := range s {
		if r < 0x20 && r != '\n' && r != '\r' && r != '\t' {
			return false
		}
	}
	return true
}
