package store

import (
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