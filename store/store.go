package store

import (
	"encoding/binary"
    "errors"
	"os"
	)
var errCorruptEntry = errors.New("entry is cut off or corrupted")

const (
	flagSet       byte = 0
	flagTombstone byte = 1
	headerSize         = 9 
)

func encodeEntry(flag byte, key string, value []byte) []byte {
	keyBytes := []byte(key)
	buf := make([]byte, headerSize+len(keyBytes)+len(value))

	buf[0] = flag
	binary.BigEndian.PutUint32(buf[1:5], uint32(len(keyBytes)))
	binary.BigEndian.PutUint32(buf[5:9], uint32(len(value)))
	copy(buf[headerSize:], keyBytes)
	copy(buf[headerSize+len(keyBytes):], value)

	return buf
}
func decodeEntry(buf []byte) (byte, string, []byte, error) {
	if len(buf) < headerSize {
		return 0, "", nil, errCorruptEntry
	}
	flag := buf[0]
	keyLen := int(binary.BigEndian.Uint32(buf[1:5]))
	valLen := int(binary.BigEndian.Uint32(buf[5:9]))
	if len(buf) < headerSize+keyLen+valLen {
		return 0, "", nil, errCorruptEntry
	}
	key := string(buf[headerSize : headerSize+keyLen])
	value := buf[headerSize+keyLen : headerSize+keyLen+valLen]
	return flag, key, value, nil
}
type Index map[string]int64

type Log struct {
    file  *os.File
    size  int64
    index Index
}

func (idx Index) Put(key string, offset int64) {
    idx[key] = offset
}

func (idx Index) Get(key string) (int64, bool) {
    offset, exists := idx[key]
    return offset, exists
}

func OpenLog(path string) (*Log, error) {
    f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
    if err != nil {
        return nil, err
    }

    info, err := f.Stat()
    if err != nil {
        f.Close()
        return nil, err
    }

    return &Log{
        file:  f,
        size:  info.Size(),
        index: make(Index),
    }, nil
}

func (l *Log) Append(flag byte, key string, value []byte) (int64, int, error) {
	buf := encodeEntry(flag, key, value)
	n, err := l.file.Write(buf)
	if err != nil {
		return 0, 0, err
	}
	offset := l.size
	l.size += int64(n)
	l.index.Put(key, offset)
	return offset, n, nil
}

func (l *Log) Close() error {
	return l.file.Close()
}