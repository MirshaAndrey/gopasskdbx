package db_test

import (
	"os"
	"path/filepath"
	"testing"

	"gopasskdbx/internal/db"
)

var testPassword = []byte("SuperSecret123!")

// tempDB returns a path inside t.TempDir() for a fresh database file.
func tempDB(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "test.kdbx")
}

// ── Create / Open ─────────────────────────────────────────────────────────────

func TestCreate_CreatesFile(t *testing.T) {
	path := tempDB(t)
	if err := db.Create(path, testPassword); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("database file was not created")
	}
}

func TestCreate_RejectsExistingFile(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)
	if err := db.Create(path, testPassword); err == nil {
		t.Fatal("expected error when creating over existing file")
	}
}

func TestOpen_EmptyDatabase(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)

	database, err := db.Open(path, testPassword)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if len(database.Entries()) != 0 {
		t.Error("new database should have zero entries")
	}
}

func TestOpen_WrongPassword(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)

	_, err := db.Open(path, []byte("wrongpassword"))
	if err == nil {
		t.Fatal("expected error with wrong master password")
	}
}

func TestOpenReadOnly(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)

	database, err := db.OpenReadOnly(path, testPassword)
	if err != nil {
		t.Fatalf("OpenReadOnly: %v", err)
	}
	if len(database.Entries()) != 0 {
		t.Error("new database should have zero entries")
	}
}

// ── AddEntry / Save / reload ──────────────────────────────────────────────────

func TestAddEntry_PersistsAfterReopen(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)

	d, _ := db.Open(path, testPassword)
	d.AddEntry("GitHub", "alice@example.com", "gh-secret")
	if err := d.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	d2, err := db.Open(path, testPassword)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	entries := d2.Entries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].GetTitle() != "GitHub" {
		t.Errorf("title: got %q, want %q", entries[0].GetTitle(), "GitHub")
	}
	if entries[0].GetContent("UserName") != "alice@example.com" {
		t.Errorf("username mismatch")
	}
	if entries[0].GetPassword() != "gh-secret" {
		t.Error("password mismatch")
	}
}

// ── DeleteEntry ───────────────────────────────────────────────────────────────

func TestDeleteEntry(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)

	d, _ := db.Open(path, testPassword)
	d.AddEntry("Service A", "user1", "pass1")
	d.AddEntry("Service B", "user2", "pass2")
	d.Save()

	d2, _ := db.Open(path, testPassword)
	if err := d2.DeleteEntry(0); err != nil {
		t.Fatalf("DeleteEntry: %v", err)
	}
	d2.Save()

	d3, _ := db.Open(path, testPassword)
	entries := d3.Entries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry after delete, got %d", len(entries))
	}
	if entries[0].GetTitle() != "Service B" {
		t.Errorf("wrong entry remaining: %q", entries[0].GetTitle())
	}
}

func TestDeleteEntry_InvalidIndex(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)
	d, _ := db.Open(path, testPassword)
	if err := d.DeleteEntry(99); err == nil {
		t.Fatal("expected error for out-of-bounds index")
	}
}

// ── UpdateEntry ───────────────────────────────────────────────────────────────

func TestUpdateEntry(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)

	d, _ := db.Open(path, testPassword)
	d.AddEntry("OldTitle", "olduser", "oldpass")
	d.Save()

	d2, _ := db.Open(path, testPassword)
	if err := d2.UpdateEntry(0, "NewTitle", "newuser", "newpass"); err != nil {
		t.Fatalf("UpdateEntry: %v", err)
	}
	d2.Save()

	d3, _ := db.Open(path, testPassword)
	e := d3.Entries()[0]
	if e.GetTitle() != "NewTitle" {
		t.Errorf("title: got %q, want %q", e.GetTitle(), "NewTitle")
	}
	if e.GetContent("UserName") != "newuser" {
		t.Errorf("username mismatch")
	}
	if e.GetPassword() != "newpass" {
		t.Error("password mismatch")
	}
}

func TestUpdateEntry_EmptyFieldsKeptOld(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)

	d, _ := db.Open(path, testPassword)
	d.AddEntry("MyService", "myuser", "mypass")
	d.Save()

	d2, _ := db.Open(path, testPassword)
	// Empty strings → keep existing values
	if err := d2.UpdateEntry(0, "", "", ""); err != nil {
		t.Fatalf("UpdateEntry: %v", err)
	}
	d2.Save()

	d3, _ := db.Open(path, testPassword)
	e := d3.Entries()[0]
	if e.GetTitle() != "MyService" {
		t.Errorf("title should be unchanged, got %q", e.GetTitle())
	}
}

// ── FindEntries ───────────────────────────────────────────────────────────────

func TestFindEntries_Substring(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)

	d, _ := db.Open(path, testPassword)
	d.AddEntry("GitHub", "u1", "p1")
	d.AddEntry("GitLab", "u2", "p2")
	d.AddEntry("Google", "u3", "p3")
	d.Save()

	d2, _ := db.Open(path, testPassword)
	matches := db.FindEntries(d2.Entries(), "git")
	if len(matches) != 2 {
		t.Errorf("expected 2 matches for 'git', got %d", len(matches))
	}
}

func TestFindEntries_CaseInsensitive(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)

	d, _ := db.Open(path, testPassword)
	d.AddEntry("GitHub", "u", "p")
	d.Save()

	d2, _ := db.Open(path, testPassword)
	matches := db.FindEntries(d2.Entries(), "GITHUB")
	if len(matches) != 1 {
		t.Errorf("expected 1 case-insensitive match, got %d", len(matches))
	}
}

func TestFindEntries_NoMatch(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)

	d, _ := db.Open(path, testPassword)
	d.AddEntry("GitHub", "u", "p")
	d.Save()

	d2, _ := db.Open(path, testPassword)
	matches := db.FindEntries(d2.Entries(), "zzznomatch")
	if len(matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(matches))
	}
}

// ── AtomicSave ────────────────────────────────────────────────────────────────

func TestAtomicSave_NoTempFilesLeft(t *testing.T) {
	path := tempDB(t)
	db.Create(path, testPassword)

	d, _ := db.Open(path, testPassword)
	d.AddEntry("Test", "u", "p")
	if err := d.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// No .gopasskdbx-*.tmp files should remain
	tmpPattern := filepath.Join(filepath.Dir(path), ".gopasskdbx-*.tmp")
	matches, _ := filepath.Glob(tmpPattern)
	if len(matches) != 0 {
		t.Errorf("temp files left after save: %v", matches)
	}

	// Database must still be valid
	d2, err := db.Open(path, testPassword)
	if err != nil {
		t.Fatalf("database corrupted after atomic save: %v", err)
	}
	if len(d2.Entries()) != 1 {
		t.Error("entry not persisted")
	}
}
