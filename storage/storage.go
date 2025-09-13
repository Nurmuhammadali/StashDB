package storage

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

// Tombstone marker for deleted keys
const Tombstone = "__deleted__"

// Record represents the position and size of a key-value entry in the log file
type Record struct {
	Offset int64
	Size   int
}

// Bitcask is a simple key-value store using append-only log and in-memory index
type Bitcask struct {
	mu    sync.RWMutex      // protects concurrent access
	index map[string]Record // in-memory index: key -> record location
	file  *os.File          // log file for persistence
}

// NewBitcask initializes a new Bitcask instance with the given log file path
func NewBitcask(path string) (*Bitcask, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	return &Bitcask{
		index: make(map[string]Record),
		file:  f,
	}, nil
}

// Set writes a new key-value pair to the log file and updates the in-memory index
func (b *Bitcask) Set(key, value string) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	// move to the end of the file
	offset, err := b.file.Seek(0, os.SEEK_END)
	if err != nil {
		return err
	}

	// write data in format "key=value"
	data := fmt.Sprintf("%s=%s\n", key, value)
	_, err = b.file.WriteString(data)
	if err != nil {
		return err
	}

	// update in-memory index
	b.index[key] = Record{Offset: offset, Size: len(data)}
	return nil
}

// Get retrieves the value of a key from the log file using the index
func (b *Bitcask) Get(key string) (string, bool) {
	b.mu.RLock()
	rec, ok := b.index[key]
	b.mu.RUnlock()
	if !ok {
		return "", false
	}

	// read the record from file
	buf := make([]byte, rec.Size)
	_, err := b.file.ReadAt(buf, rec.Offset)
	if err != nil {
		return "", false
	}

	// parse "key=value"
	parts := strings.SplitN(string(buf), "=", 2)
	if len(parts) != 2 {
		return "", false
	}

	// check if the value is tombstone (deleted)
	if parts[1] == Tombstone {
		return "", false
	}

	return strings.TrimSpace(parts[1]), true
}

// Del writes a tombstone record for the given key and removes it from the index
func (b *Bitcask) Del(key string) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	// move to the end of the file
	_, err := b.file.Seek(0, os.SEEK_END)
	if err != nil {
		return err
	}

	// write tombstone marker
	data := fmt.Sprintf("%s=%s\n", key, Tombstone)
	_, err = b.file.WriteString(data)
	if err != nil {
		return err
	}

	// remove from index
	delete(b.index, key)
	return nil
}
