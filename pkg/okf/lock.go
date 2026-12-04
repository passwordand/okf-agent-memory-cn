package okf

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

var processBundleLocks sync.Map // canonical lockPath -> chan struct{} (cap 1)

func acquireProcessLock(lockPath string, deadline time.Time) (func(), error) {
	key := filepath.Clean(lockPath)
	if runtime.GOOS == "windows" {
		key = strings.ToLower(key)
	}
	chAny, _ := processBundleLocks.LoadOrStore(key, make(chan struct{}, 1))
	ch := chAny.(chan struct{})

	wait := time.Until(deadline)
	if wait <= 0 {
		select {
		case ch <- struct{}{}:
			return func() { <-ch }, nil
		default:
			return nil, fmt.Errorf("timed out waiting for bundle write lock %q", lockPath)
		}
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case ch <- struct{}{}:
		return func() { <-ch }, nil
	case <-timer.C:
		return nil, fmt.Errorf("timed out waiting for bundle write lock %q", lockPath)
	}
}

const (
	// bundleWriteLockFile is the dot-prefixed lock file created inside a bundle root
	// to serialize concurrent local Read-Modify-Write transactions across processes.
	// Dot-prefixed files are ignored by LoadBundle, Validate, and vault sync scanners.
	bundleWriteLockFile = ".okf-write.lock"

	defaultLockTimeout  = 10 * time.Second
	defaultStaleLockAge = 30 * time.Second
)

// ErrConcurrentModification is returned by SaveConcept when an existing concept
// loaded via LoadBundle was modified on disk by another writer before SaveConcept
// acquired the bundle lock (Optimistic Concurrency Check / CAS failure).
var ErrConcurrentModification = errors.New("concurrent modification detected")

// ErrConceptNotFound is returned by UpdateConcept when the target concept ID
// does not exist in the loaded bundle.
var ErrConceptNotFound = errors.New("concept not found")

func hashConceptContent(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// WithBundleLock acquires an exclusive cross-process write lock for the bundle
// at bundleDir, executes fn, and releases the lock.
func WithBundleLock(bundleDir string, fn func() error) error {
	return withBundleLockConfig(bundleDir, defaultLockTimeout, defaultStaleLockAge, fn)
}

func withBundleLockConfig(bundleDir string, timeout, staleAge time.Duration, fn func() error) error {
	if err := os.MkdirAll(bundleDir, 0o755); err != nil {
		return fmt.Errorf("failed to create bundle directory for lock: %w", err)
	}

	lockPath, err := ensureWithinRoot(bundleDir, bundleWriteLockFile)
	if err != nil {
		return fmt.Errorf("unsafe bundle lock path: %w", err)
	}

	releaseFileLock, err := acquireFileLock(lockPath, timeout, staleAge)
	if err != nil {
		return err
	}
	defer releaseFileLock()

	return fn()
}

func acquireFileLock(lockPath string, timeout, staleAge time.Duration) (func(), error) {
	deadline := time.Now().Add(timeout)
	releaseProc, err := acquireProcessLock(lockPath, deadline)
	if err != nil {
		return nil, fmt.Errorf("timed out waiting for bundle write lock %q after %s", lockPath, timeout)
	}

	backoff := 500 * time.Microsecond
	const maxBackoff = 15 * time.Millisecond
	const staleCheckInterval = 40 * time.Millisecond
	nextStaleCheck := time.Now().Add(staleCheckInterval)

	for {
		// #nosec G304 -- lockPath is confined to bundle root via ensureWithinRoot
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			meta := fmt.Sprintf("pid=%d\nacquired_at=%s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339Nano))
			_, _ = f.WriteString(meta)
			_ = f.Close()

			return func() {
				removeLockFile(lockPath)
				releaseProc()
			}, nil
		}

		// Windows NTFS 在锁文件刚被删除（DELETE_PENDING）或短暂被并发/杀软句柄占用时，
		// OpenFile(O_CREATE|O_EXCL) 可能短暂返回 ErrPermission 而非 ErrExist，按退避重试直至超时。
		isTransientWindowsLockErr := runtime.GOOS == "windows" && errors.Is(err, os.ErrPermission)
		if !errors.Is(err, os.ErrExist) && !isTransientWindowsLockErr {
			releaseProc()
			return nil, fmt.Errorf("failed to acquire bundle write lock %q: %w", lockPath, err)
		}

		if staleAge > 0 && errors.Is(err, os.ErrExist) && !time.Now().Before(nextStaleCheck) {
			nextStaleCheck = time.Now().Add(staleCheckInterval)
			if isLockStale(lockPath, staleAge) {
				removeLockFile(lockPath)
				continue
			}
		}

		if time.Now().After(deadline) {
			releaseProc()
			return nil, fmt.Errorf("timed out waiting for bundle write lock %q after %s", lockPath, timeout)
		}

		time.Sleep(backoff)
		if backoff < maxBackoff {
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
		}
	}
}

func removeLockFile(lockPath string) {
	for i := 0; i < 50; i++ {
		err := os.Remove(lockPath)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			return
		}
		if runtime.GOOS != "windows" {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func isLockStale(lockPath string, staleAge time.Duration) bool {
	// #nosec G304 -- lockPath is confined to bundle root via ensureWithinRoot
	if data, err := os.ReadFile(lockPath); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if after, ok := strings.CutPrefix(strings.TrimSpace(line), "acquired_at="); ok {
				if ts, parseErr := time.Parse(time.RFC3339Nano, strings.TrimSpace(after)); parseErr == nil {
					return time.Since(ts) > staleAge
				}
			}
		}
	}
	info, err := os.Stat(lockPath)
	if err != nil {
		return false
	}
	return time.Since(info.ModTime()) > staleAge
}
