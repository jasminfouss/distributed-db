package store

import (
	"encoding/binary"
    "errors"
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