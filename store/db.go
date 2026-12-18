package store
import "errors"

var ErrKeyNotFound = errors.New("key not found")

type DB struct {
    log *Log
}
func Open(path string) (*DB, error) {
    log, err := OpenLog(path)
    if err != nil {
        return nil, err
    }

    return &DB{
        log: log,
    }, nil
}
func (db *DB) Close() error {
    return db.log.Close()
}
func (db *DB) Set(key string, value []byte) error {
    _, _, err := db.log.Append(flagSet, key, value)
    return err
}

func (db *DB) Get(key string) ([]byte, error) {
    offset, exists := db.log.index.Get(key)

    if !exists {
        return nil, ErrKeyNotFound
    }

    flag, storedKey, value, err := db.log.ReadEntry(offset)
    if err != nil {
        return nil, err
    }

    if flag != flagSet || storedKey != key {
        return nil, errCorruptEntry
    }

    return value, nil
}
func (db *DB) Delete(key string) error {
    _, exists := db.log.index.Get(key)

    if !exists {
        return ErrKeyNotFound
    }

    _, _, err := db.log.Append(flagTombstone, key, nil)
    return err
}