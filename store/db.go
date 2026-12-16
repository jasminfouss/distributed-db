package store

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
