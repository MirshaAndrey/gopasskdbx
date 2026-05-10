package db

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tobischo/gokeepasslib/v3"
	"github.com/tobischo/gokeepasslib/v3/wrappers"
)

// DB wraps a gokeepasslib.Database with its file path and credentials.
type DB struct {
	inner *gokeepasslib.Database
	path  string
}

// Create creates a new, empty KDBX database at the given path.
// Returns an error if the file already exists.
func Create(path string, masterPassword []byte) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("файл %s уже существует", path)
	}

	inner := gokeepasslib.NewDatabase()
	inner.Credentials = gokeepasslib.NewPasswordCredentials(string(masterPassword))

	// gokeepasslib.NewDatabase() pre-populates Groups[0] with a "Sample Entry".
	// Replace it entirely with a clean, empty root group.
	rootGroup := gokeepasslib.NewGroup()
	rootGroup.Name = "Root"
	rootGroup.Entries = nil // guard against any default entries from NewGroup()
	inner.Content.Root.Groups = []gokeepasslib.Group{rootGroup}

	if err := atomicSave(inner, path); err != nil {
		return err
	}
	return nil
}

// Open opens and decodes a KDBX database for reading and writing.
func Open(path string, masterPassword []byte) (*DB, error) {
	return openInternal(path, masterPassword, false)
}

// OpenReadOnly opens a KDBX database for reading only (safer for list/get).
func OpenReadOnly(path string, masterPassword []byte) (*DB, error) {
	return openInternal(path, masterPassword, true)
}

func openInternal(path string, masterPassword []byte, readOnly bool) (*DB, error) {
	flag := os.O_RDWR
	if readOnly {
		flag = os.O_RDONLY
	}

	file, err := os.OpenFile(path, flag, 0644)
	if err != nil {
		return nil, fmt.Errorf("файл %q не найден. Запустите 'create'", path)
	}
	defer file.Close()

	inner := gokeepasslib.NewDatabase()
	inner.Credentials = gokeepasslib.NewPasswordCredentials(string(masterPassword))

	if err := gokeepasslib.NewDecoder(file).Decode(inner); err != nil {
		return nil, fmt.Errorf("ошибка доступа: неверный пароль или повреждён файл")
	}

	inner.UnlockProtectedEntries()
	return &DB{inner: inner, path: path}, nil
}

// Save atomically writes the database back to disk.
// Writes to a temp file first, then renames — prevents corruption on crash.
func (d *DB) Save() error {
	d.inner.LockProtectedEntries()
	defer d.inner.UnlockProtectedEntries()
	return atomicSave(d.inner, d.path)
}

// Entries returns all entries in the root group.
func (d *DB) Entries() []gokeepasslib.Entry {
	if len(d.inner.Content.Root.Groups) == 0 {
		return nil
	}
	return d.inner.Content.Root.Groups[0].Entries
}

// AllMatches wraps every entry in a Match with its original index.
// Convenient as a starting point for fuzzy filtering in TUI and CLI.
func (d *DB) AllMatches() []Match {
	entries := d.Entries()
	all := make([]Match, len(entries))
	for i, e := range entries {
		all[i] = Match{Index: i, Entry: e}
	}
	return all
}

// AddEntry appends a new entry to the root group.
func (d *DB) AddEntry(title, username, password string) {
	entry := gokeepasslib.NewEntry()
	entry.Values = append(entry.Values, mkValue("Title", title))
	entry.Values = append(entry.Values, mkValue("UserName", username))
	entry.Values = append(entry.Values, mkProtectedValue("Password", password))
	d.inner.Content.Root.Groups[0].Entries = append(
		d.inner.Content.Root.Groups[0].Entries, entry,
	)
}

// DeleteEntry removes the entry at the given index.
func (d *DB) DeleteEntry(index int) error {
	entries := d.inner.Content.Root.Groups[0].Entries
	if index < 0 || index >= len(entries) {
		return fmt.Errorf("неверный индекс записи: %d", index)
	}
	d.inner.Content.Root.Groups[0].Entries = append(
		entries[:index], entries[index+1:]...,
	)
	return nil
}

// UpdateEntry updates fields of the entry at the given index.
// Empty strings mean "keep existing value".
func (d *DB) UpdateEntry(index int, title, username, password string) error {
	entries := d.inner.Content.Root.Groups[0].Entries
	if index < 0 || index >= len(entries) {
		return fmt.Errorf("неверный индекс записи: %d", index)
	}

	entry := &d.inner.Content.Root.Groups[0].Entries[index]
	updated := map[string]string{}
	if title != "" {
		updated["Title"] = title
	}
	if username != "" {
		updated["UserName"] = username
	}
	if password != "" {
		updated["Password"] = password
	}

	for i, v := range entry.Values {
		if newVal, ok := updated[v.Key]; ok {
			entry.Values[i].Value.Content = newVal
		}
	}
	return nil
}

// FindEntries searches entries whose title contains query (case-insensitive).
// Returns a slice of (originalIndex, entry) pairs.
type Match struct {
	Index int
	Entry gokeepasslib.Entry
}

func FindEntries(entries []gokeepasslib.Entry, query string) []Match {
	query = strings.ToLower(query)
	var matches []Match
	for i, entry := range entries {
		if strings.Contains(strings.ToLower(entry.GetTitle()), query) {
			matches = append(matches, Match{Index: i, Entry: entry})
		}
	}
	return matches
}

// ── private helpers ──────────────────────────────────────────────────────────

// atomicSave writes the database to a temp file and renames it atomically.
func atomicSave(inner *gokeepasslib.Database, path string) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".gopasskdbx-*.tmp")
	if err != nil {
		return fmt.Errorf("ошибка создания временного файла: %w", err)
	}
	tmpName := tmp.Name()

	// Clean up temp file if anything goes wrong before rename
	ok := false
	defer func() {
		tmp.Close()
		if !ok {
			os.Remove(tmpName)
		}
	}()

	if err := gokeepasslib.NewEncoder(tmp).Encode(inner); err != nil {
		return fmt.Errorf("ошибка кодирования базы: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("ошибка записи временного файла: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("ошибка сохранения файла: %w", err)
	}
	ok = true
	return nil
}

func mkValue(key, value string) gokeepasslib.ValueData {
	return gokeepasslib.ValueData{Key: key, Value: gokeepasslib.V{Content: value}}
}

func mkProtectedValue(key, value string) gokeepasslib.ValueData {
	return gokeepasslib.ValueData{
		Key:   key,
		Value: gokeepasslib.V{Content: value, Protected: wrappers.BoolWrapper{Bool: true}},
	}
}
