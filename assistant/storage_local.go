package assistant

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"unicode/utf16"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/opt"
)

// ReadLocalStorage reads localStorage from the Chrome user data directory.
func ReadLocalStorage(userDataDir string, domain string) ([]StorageEntry, error) {
	dbDir := filepath.Join(userDataDir, "Default", "Local Storage", "leveldb")

	if _, err := os.Stat(dbDir); err != nil {
		return nil, fmt.Errorf("read localStorage: dir not found: %s", dbDir)
	}

	// Copy to temp dir to avoid lock conflicts.
	tmpDir, err := copyDir(dbDir)
	if err != nil {
		return nil, fmt.Errorf("read localStorage: copy dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	db, err := leveldb.OpenFile(tmpDir, &opt.Options{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("read localStorage: open leveldb: %w", err)
	}
	defer db.Close()

	var entries []StorageEntry
	iter := db.NewIterator(nil, nil)
	defer iter.Release()

	for iter.Next() {
		key := iter.Key()
		value := iter.Value()

		origin, storageKey, ok := parseLocalStorageKey(key)
		if !ok {
			continue
		}

		host := extractHost(origin)
		if !MatchDomain(host, domain) {
			continue
		}

		val := smartDecode(value)

		entries = append(entries, StorageEntry{
			Domain: host,
			Key:    smartDecode([]byte(storageKey)),
			Value:  val,
			Type:   "localStorage",
		})
	}
	return entries, nil
}

// parseLocalStorageKey parses a LevelDB key of format: _<origin>\x00\x01<key>
func parseLocalStorageKey(raw []byte) (origin, key string, ok bool) {
	if len(raw) < 3 || raw[0] != '_' {
		return "", "", false
	}

	// Find the separator \x00\x01
	sep := []byte{0x00, 0x01}
	idx := bytes.Index(raw[1:], sep)
	if idx < 0 {
		return "", "", false
	}

	origin = string(raw[1 : 1+idx])
	key = string(raw[1+idx+2:])
	return origin, key, true
}

// extractHost extracts the hostname (without port) from an origin string like "https://example.com:8080".
func extractHost(origin string) string {
	u, err := url.Parse(origin)
	if err != nil {
		u, err = url.Parse("https://" + origin)
		if err != nil {
			return origin
		}
	}
	if u.Hostname() != "" {
		return u.Hostname()
	}
	return origin
}

// decodeUTF16LE decodes a UTF-16LE byte slice to a UTF-8 string.
func decodeUTF16LE(data []byte) string {
	if len(data)%2 != 0 {
		return string(data)
	}
	u16s := make([]uint16, len(data)/2)
	for i := range u16s {
		u16s[i] = binary.LittleEndian.Uint16(data[i*2:])
	}
	runes := utf16.Decode(u16s)
	return string(runes)
}

// looksLikeUTF16LE checks if data appears to be UTF-16LE encoded.
// Heuristic: even length, and for ASCII-range text every other byte is 0x00.
func looksLikeUTF16LE(data []byte) bool {
	if len(data) < 2 || len(data)%2 != 0 {
		return false
	}
	// Check first few characters: if second byte is 0x00 for ASCII chars, likely UTF-16LE.
	nullCount := 0
	checkLen := min(len(data), 20)
	for i := 1; i < checkLen; i += 2 {
		if data[i] == 0x00 {
			nullCount++
		}
	}
	return nullCount > checkLen/4 // >50% of checked positions are null
}

// smartDecode tries to detect encoding and decode appropriately.
func smartDecode(data []byte) string {
	if looksLikeUTF16LE(data) {
		return decodeUTF16LE(data)
	}
	return string(data)
}

// copyDir copies a directory (including subdirectories) to a temp location.
func copyDir(src string) (string, error) {
	tmpDir, err := os.MkdirTemp("", "cdpgo-leveldb-*")
	if err != nil {
		return "", err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		os.RemoveAll(tmpDir)
		return "", err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(tmpDir, entry.Name())

		if entry.IsDir() {
			// Recursively copy subdirectory.
			if err := os.MkdirAll(dstPath, 0755); err != nil {
				os.RemoveAll(tmpDir)
				return "", fmt.Errorf("mkdir %s: %w", entry.Name(), err)
			}
			subEntries, err := os.ReadDir(srcPath)
			if err != nil {
				continue
			}
			for _, sub := range subEntries {
				if sub.IsDir() {
					continue // only one level deep
				}
				if err := copyFile(
					filepath.Join(srcPath, sub.Name()),
					filepath.Join(dstPath, sub.Name()),
				); err != nil {
					continue
				}
			}
			continue
		}

		if err := copyFile(srcPath, dstPath); err != nil {
			os.RemoveAll(tmpDir)
			return "", fmt.Errorf("copy %s: %w", entry.Name(), err)
		}
	}
	return tmpDir, nil
}

func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		dstFile.Close()
		return err
	}
	return dstFile.Close()
}
