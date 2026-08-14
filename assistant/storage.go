package assistant

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/rongchenglong21-lang/cdpgo/js"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// StorageEntry represents a single storage record.
type StorageEntry struct {
	Domain string // domain/origin
	Key    string
	Value  string
	Type   string // "cookie", "localStorage", "sessionStorage", "indexedDB"
}

// ReadAllStorage reads cookies, localStorage, and indexedDB from the Chrome user data dir.
// sessionStorage is not persisted to disk — use ReadSessionStorage with a live browser.
// Returns partial results alongside any errors encountered.
func ReadAllStorage(userDataDir string, domain string) ([]StorageEntry, error) {
	var all []StorageEntry
	var errs []error

	cookies, err := ReadCookies(userDataDir, domain)
	if err != nil {
		errs = append(errs, fmt.Errorf("cookies: %w", err))
	} else {
		all = append(all, cookies...)
	}

	local, err := ReadLocalStorage(userDataDir, domain)
	if err != nil {
		errs = append(errs, fmt.Errorf("localStorage: %w", err))
	} else {
		all = append(all, local...)
	}

	idb, err := ReadIndexedDB(userDataDir, domain)
	if err != nil {
		errs = append(errs, fmt.Errorf("indexedDB: %w", err))
	} else {
		all = append(all, idb...)
	}

	if len(all) == 0 && len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return all, errors.Join(errs...)
}

// ReadSessionStorage reads sessionStorage from a running browser via CDP.
// sessionStorage is not persisted to disk, so a live tab is required.
// The tab's current origin is used as the domain label (not the caller's domain parameter).
func ReadSessionStorage(t *tab.CdpTab, domain string) ([]StorageEntry, error) {
	// Verify the tab's current origin matches the requested domain.
	actualHost, err := js.EvalAs[string](t, "location.hostname")
	if err != nil {
		return nil, fmt.Errorf("read sessionStorage: get hostname: %w", err)
	}
	if !MatchDomain(actualHost, domain) {
		return nil, fmt.Errorf("read sessionStorage: tab is on %q, not matching %q", actualHost, domain)
	}

	raw, err := js.Eval(t, `(function() {
		var entries = [];
		for (var i = 0; i < sessionStorage.length; i++) {
			var key = sessionStorage.key(i);
			entries.push({key: key, value: sessionStorage.getItem(key)});
		}
		return entries;
	})()`)
	if err != nil {
		return nil, fmt.Errorf("read sessionStorage: %w", err)
	}

	var items []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("read sessionStorage: unmarshal: %w", err)
	}

	var entries []StorageEntry
	for _, item := range items {
		entries = append(entries, StorageEntry{
			Domain: actualHost,
			Key:    item.Key,
			Value:  item.Value,
			Type:   "sessionStorage",
		})
	}
	return entries, nil
}
