package file

import (
	"sync"
	"time"
)

// FileContent holds the cached bytes for a file plus the metadata the store
// needs to enforce lifespan and size limits. The Content slice is filled in
// place as the file is streamed (see SendFileShip), and Loaded flips to true
// once the producer signals completion via MarkLoaded.
type FileContent struct {
	Path     string
	Content  []byte
	Capacity int // total expected size; len(Content) grows during load
	Loaded   bool
	LoadedAt time.Time
	mu       sync.Mutex
}

// NewFileContent creates an unloaded entry sized for the upcoming write.
func NewFileContent(path string, length int) *FileContent {
	return &FileContent{
		Path:     path,
		Content:  make([]byte, 0, length),
		Capacity: length,
		Loaded:   false,
		LoadedAt: time.Now(),
	}
}

// Append accumulates streamed bytes into the cache buffer.
func (fc *FileContent) Append(buf []byte) {
	fc.mu.Lock()
	fc.Content = append(fc.Content, buf...)
	fc.mu.Unlock()
}

// MarkLoaded flips the entry to the loaded state and refreshes LoadedAt so
// the lifespan timer counts from completion, not from allocation.
func (fc *FileContent) MarkLoaded() {
	fc.mu.Lock()
	fc.Loaded = true
	fc.LoadedAt = time.Now()
	fc.mu.Unlock()
}

// IsLoaded returns true once the producer has called MarkLoaded.
func (fc *FileContent) IsLoaded() bool {
	fc.mu.Lock()
	defer fc.mu.Unlock()
	return fc.Loaded
}
