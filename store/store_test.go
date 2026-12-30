package store

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestAppendOffsets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")

	log, err := OpenLog(path)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()

	offset, size, err := log.Append(flagSet, "city", []byte("Agadir"))
	if err != nil {
		t.Fatal(err)
	}
	if offset != 0 || size != 19 {
		t.Errorf("first entry: got offset %d size %d", offset, size)
	}
}
func TestAppendUpdatesIndex(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")

	log, err := OpenLog(path)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()

	_, _, err = log.Append(flagSet, "name", []byte("Alex"))
	if err != nil {
		t.Fatal(err)
	}

	offset, exists := log.index.Get("name")

	if !exists {
		t.Fatal("name was not added to index")
	}

	if offset != 0 {
		t.Errorf("expected offset 0, got %d", offset)
	}
}
func TestSet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	err = db.Set("name", []byte("Alex"))
	if err != nil {
		t.Fatal(err)
	}

	offset, exists := db.log.index.Get("name")

	if !exists {
		t.Fatal("name was not added to index")
	}

	if offset != 0 {
		t.Errorf("expected offset 0, got %d", offset)
	}
}
func TestGet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	err = db.Set("name", []byte("Alex"))
	if err != nil {
		t.Fatal(err)
	}

	value, err := db.Get("name")
	if err != nil {
		t.Fatal(err)
	}

	if string(value) != "Alex" {
		t.Errorf("expected Alex, got %s", value)
	}
}
func TestDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	err = db.Set("name", []byte("Alex"))
	if err != nil {
		t.Fatal(err)
	}

	err = db.Delete("name")
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Get("name")

	if err != ErrKeyNotFound {
		t.Errorf("expected ErrKeyNotFound, got %v", err)
	}
}
func TestRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := db.Set("name", []byte("Alex")); err != nil {
		t.Fatal(err)
	}

	if err := db.Set("name", []byte("Jasmin")); err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	value, err := db.Get("name")
	if err != nil {
		t.Fatal(err)
	}

	if string(value) != "Jasmin" {
		t.Fatalf("expected Jasmin, got %s", value)
	}
}
func TestRecoveryWithDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := db.Set("city", []byte("Agadir")); err != nil {
		t.Fatal(err)
	}

	if err := db.Delete("city"); err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Get("city")
	if err != ErrKeyNotFound {
		t.Fatalf("expected ErrKeyNotFound after recovery, got %v", err)
	}
}

func TestRecoveryFromIncompleteEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := db.Set("city", []byte("Agadir")); err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}

	incomplete := encodeEntry(flagSet, "country", []byte("Morocco"))
	if _, err := f.Write(incomplete[:12]); err != nil {
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	value, err := db.Get("city")
	if err != nil {
		t.Fatal(err)
	}

	if string(value) != "Agadir" {
		t.Fatalf("expected Agadir, got %s", value)
	}

	_, err = db.Get("country")
	if err != ErrKeyNotFound {
		t.Fatalf("expected ErrKeyNotFound, got %v", err)
	}
}
func TestSyncFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "database.log")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.log.syncFile = func() error {
		return errors.New("simulated sync failure")
	}

	err = db.Set("name", []byte("Jasmin"))
	if err == nil {
		t.Fatal("expected sync failure")
	}

	value, err := db.Get("name")
	if err != nil {
		t.Fatalf("Get should still work: %v", err)
	}

	if string(value) != "Jasmin" {
		t.Fatalf("expected Jasmin, got %s", value)
	}

	err = db.Set("city", []byte("Agadir"))
	if err == nil {
		t.Fatal("expected subsequent write to be rejected")
	}
}
func TestSuccessfulSync(t *testing.T) {
	path := filepath.Join(t.TempDir(), "database.log")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	syncCalls := 0

	db.log.syncFile = func() error {
		syncCalls++
		return nil
	}

	if err := db.Set("name", []byte("Jasmin")); err != nil {
		t.Fatal(err)
	}

	if syncCalls != 1 {
		t.Fatalf("expected Sync to be called once, got %d", syncCalls)
	}
}

func TestWriteFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "database.log")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.log.writeFile = func([]byte) (int, error) {
		return 0, errors.New("simulated write failure")
	}

	if err := db.Set("name", []byte("Jasmin")); err == nil {
		t.Fatal("expected write failure")
	}

	if err := db.Set("city", []byte("Agadir")); err == nil {
		t.Fatal("expected subsequent write to be rejected")
	}
}

func TestShortWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "database.log")

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.log.writeFile = func(buf []byte) (int, error) {
		return len(buf) - 1, nil
	}

	if err := db.Set("name", []byte("Jasmin")); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("expected io.ErrShortWrite, got %v", err)
	}

	if err := db.Set("city", []byte("Agadir")); err == nil {
		t.Fatal("expected subsequent write to be rejected")
	}
}
