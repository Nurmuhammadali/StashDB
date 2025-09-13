package storage

import (
	"os"
	"strings"
)

// Compact → discards old records and keeps only the latest valid entries
func (b *Bitcask) Compact() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	tmpPath := "data.log.compact"
	tmpFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer tmpFile.Close()

	newIndex := make(map[string]Record)

	for key, rec := range b.index {
		buf := make([]byte, rec.Size)
		_, err := b.file.ReadAt(buf, rec.Offset)
		if err != nil {
			return err
		}

		parts := strings.SplitN(string(buf), "=", 2)
		if len(parts) == 2 && parts[1] != Tombstone {
			offset, _ := tmpFile.Seek(0, os.SEEK_END)
			_, err := tmpFile.Write(buf)
			if err != nil {
				return err
			}
			newIndex[key] = Record{Offset: offset, Size: rec.Size}
		}
	}

	// Old file close, create new file
	b.file.Close()
	if err := os.Rename(tmpPath, "data.log"); err != nil {
		return err
	}

	// New file create
	b.file, err = os.OpenFile("data.log", os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}

	b.index = newIndex
	return nil
}
