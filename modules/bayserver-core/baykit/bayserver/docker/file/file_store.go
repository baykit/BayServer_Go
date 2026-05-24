package file

import (
	"sync"
	"time"

	"bayserver-core/baykit/bayserver/util/baylog"
)

// File cache lookup outcomes. STARTED means we registered an empty entry
// and the caller is expected to populate it. READING means another caller
// is currently populating it. COMPLETED means it is already fully cached.
// EXCEEDED means the file is bigger than the cache budget (or no eviction
// could free enough room) and the caller should serve from disk uncached.
const (
	FILE_CONTENT_STATUS_STARTED   = 1
	FILE_CONTENT_STATUS_READING   = 2
	FILE_CONTENT_STATUS_COMPLETED = 3
	FILE_CONTENT_STATUS_EXCEEDED  = 4
)

// FileStore is an in-memory cache of file contents bounded by a byte
// budget and a per-entry lifespan. It is shared across requests, so
// every public operation guards state with the embedded mutex.
type FileStore struct {
	lifespan   time.Duration
	limitBytes int64
	totalBytes int64
	contents   map[string]*FileContent
	// keyOrder preserves insertion order so eviction has a deterministic
	// "oldest first" candidate even though the contents map itself is
	// unordered.
	keyOrder []string
	mu       sync.Mutex
}

// NewFileStore returns a fresh cache configured with the given lifespan
// (in seconds) and byte budget. A non-positive limit disables caching.
func NewFileStore(lifespanSec int, limitBytes int64) *FileStore {
	return &FileStore{
		lifespan:   time.Duration(lifespanSec) * time.Second,
		limitBytes: limitBytes,
		contents:   map[string]*FileContent{},
		keyOrder:   []string{},
	}
}

// Get resolves the cache state for path. fileSize is the on-disk size as
// already determined by the caller (avoids a redundant Stat). The returned
// FileContent is nil only when status is EXCEEDED.
func (s *FileStore) Get(path string, fileSize int64) (int, *FileContent) {
	s.mu.Lock()
	defer s.mu.Unlock()

	fc, ok := s.contents[path]
	if ok {
		if s.expired(fc) {
			baylog.Debug("Remove expired content: %s", path)
			s.removeLocked(path)
			fc = nil
		} else if fc.IsLoaded() {
			return FILE_CONTENT_STATUS_COMPLETED, fc
		} else {
			return FILE_CONTENT_STATUS_READING, fc
		}
	}

	// Either no entry, or one that just expired and was removed.
	if s.limitBytes <= 0 || fileSize > s.limitBytes {
		return FILE_CONTENT_STATUS_EXCEEDED, nil
	}
	if s.totalBytes+fileSize > s.limitBytes {
		if !s.evictLocked() {
			return FILE_CONTENT_STATUS_EXCEEDED, nil
		}
		if s.totalBytes+fileSize > s.limitBytes {
			return FILE_CONTENT_STATUS_EXCEEDED, nil
		}
	}

	fc = NewFileContent(path, int(fileSize))
	s.contents[path] = fc
	s.keyOrder = append(s.keyOrder, path)
	s.totalBytes += fileSize
	return FILE_CONTENT_STATUS_STARTED, fc
}

// Drop removes an entry from the cache regardless of state. Used when a
// load fails so a half-populated entry doesn't linger.
func (s *FileStore) Drop(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeLocked(path)
}

func (s *FileStore) expired(fc *FileContent) bool {
	return s.lifespan > 0 && time.Since(fc.LoadedAt) > s.lifespan
}

func (s *FileStore) removeLocked(path string) {
	fc, ok := s.contents[path]
	if !ok {
		return
	}
	s.totalBytes -= int64(fc.Capacity)
	delete(s.contents, path)
	for i, k := range s.keyOrder {
		if k == path {
			s.keyOrder = append(s.keyOrder[:i], s.keyOrder[i+1:]...)
			break
		}
	}
}

// evictLocked drops the oldest expired-and-loaded entry. Returns true if
// it freed any room. Entries that are still being loaded are skipped so
// in-flight producers don't lose their target buffer.
func (s *FileStore) evictLocked() bool {
	for _, path := range s.keyOrder {
		fc := s.contents[path]
		if fc == nil || !fc.IsLoaded() {
			continue
		}
		if s.expired(fc) {
			baylog.Debug("Remove expired content: %s", path)
			s.removeLocked(path)
			return true
		}
	}
	return false
}
