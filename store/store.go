package store

import (
	"encoding/binary"
	"errors"
	"os"
	"io"
)

var (
	errCorruptEntry    = errors.New("entry is corrupted")
	errIncompleteEntry = errors.New("entry is incomplete")
)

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
	writeErr error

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

	l := &Log{
		file:  f,
		size:  info.Size(),
		index: make(Index),
	}

	if err := l.rebuildIndex(); err != nil {
		f.Close()
		return nil, err
	}

	return l, nil
}

func (l *Log) Append(flag byte, key string, value []byte) (int64, int, error) {
    if l.writeErr != nil {
        return 0, 0, l.writeErr
    }

    buf := encodeEntry(flag, key, value)
    offset := l.size

    n, err := l.file.Write(buf)

    l.size += int64(n)

    if err != nil {
        l.writeErr = err
        return 0, n, err
    }

    if n != len(buf) {
        l.writeErr = io.ErrShortWrite
        return 0, n, l.writeErr
    }

    if flag == flagSet {
        l.index.Put(key, offset)
    } else if flag == flagTombstone {
        delete(l.index, key)
    } else {
        l.writeErr = errCorruptEntry
        return 0, 0, l.writeErr
    }

    if err := l.file.Sync(); err != nil {
        l.writeErr = err
        return offset, n, err
    }

    return offset, n, nil
}

func (l *Log) Close() error {
	return l.file.Close()
}
func (l *Log) ReadEntry(offset int64) (byte, string, []byte, error) {
	if offset < 0 || offset >= l.size {
		return 0, "", nil, errCorruptEntry
	}

	remaining := l.size - offset

	if remaining < int64(headerSize) {
		return 0, "", nil, errIncompleteEntry
	}

	header := make([]byte, headerSize)

	n, err := l.file.ReadAt(header, offset)
	if err != nil || n != headerSize {
		return 0, "", nil, errIncompleteEntry
	}

	keyLen := uint64(binary.BigEndian.Uint32(header[1:5]))
	valLen := uint64(binary.BigEndian.Uint32(header[5:9]))

	entrySize := uint64(headerSize) + keyLen + valLen

	if entrySize > uint64(remaining) {
		return 0, "", nil, errIncompleteEntry
	}

	buf := make([]byte, int(entrySize))
	copy(buf, header)

	payload := buf[headerSize:]

	if len(payload) > 0 {
		n, err := l.file.ReadAt(payload, offset+int64(headerSize))
		if err != nil || n != len(payload) {
			return 0, "", nil, errIncompleteEntry
		}
	}

	return decodeEntry(buf)
}
func (l *Log) rebuildIndex() error {
	var offset int64 = 0

	for offset < l.size {
		flag, key, value, err := l.ReadEntry(offset)

		if errors.Is(err, errIncompleteEntry) {
			if err := l.file.Truncate(offset); err != nil {
				return err
			}

			l.size = offset
			return nil
		}

		if err != nil {
			return err
		}

		switch flag {
		case flagSet:
			l.index.Put(key, offset)

		case flagTombstone:
			delete(l.index, key)

		default:
			return errCorruptEntry
		}

		entrySize := headerSize + len(key) + len(value)
		offset += int64(entrySize)
	}

	return nil
}
