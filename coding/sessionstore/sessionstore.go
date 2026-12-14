// Piggy local patch.

// Package sessionstore is where session logs are kept. A session is a JSONL document named by its key, which is the path the session file
// has in the default store (OS), so --session, the RPC sessionFile and a header's parentSession mean the same in every store.
package sessionstore

import (
	"io"
	"io/fs"
	"os"

	"github.com/Pi-in-Go/PiG/internal/nodeerrno"
	"github.com/Pi-in-Go/PiG/internal/nodefs"
)

// File is an open session document. It reads what the document held when it was opened and, like a file, may also show later appends.
type File interface {
	io.Reader
	io.ReaderAt
	io.Closer
	Stat() (fs.FileInfo, error)
}

// Store keeps session documents. A missing key or directory is reported with an error that matches fs.ErrNotExist.
type Store interface {
	Open(key string) (File, error)
	Stat(key string) (fs.FileInfo, error)
	// ReadDir lists the documents and directories directly under dir.
	ReadDir(dir string) ([]fs.DirEntry, error)
	MkdirAll(dir string, perm fs.FileMode) error
	// Append adds data, whole lines with their newlines, at the end of the document, creating it when it is missing. size is the
	// document's size afterwards, -1 when it is unknown. A failure to write, as opposed to open, is a *fs.PathError with Op "write".
	Append(key string, data []byte) (size int64, err error)
	// Create replaces the document with what is written, or fails with fs.ErrExist when exclusive is set and the document exists.
	// What is written is kept from the time Close returns nil.
	Create(key string, exclusive bool, perm fs.FileMode) (io.WriteCloser, error)
	Remove(key string) error
}

var current Store = OS{}

// Set replaces the store of every session. Call it before the first session is opened or listed.
func Set(store Store) { current = store }

// Get is the store sessions are kept in.
func Get() Store { return current }

// ReadFile reads a whole document of the current store.
func ReadFile(key string) ([]byte, error) {
	file, err := current.Open(key)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return io.ReadAll(file)
}

// OS keeps sessions as files, and is the default store.
type OS struct{}

func (OS) Open(key string) (File, error) {
	file, err := os.Open(key)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (OS) Stat(key string) (fs.FileInfo, error) { return os.Stat(key) }

func (OS) ReadDir(dir string) ([]fs.DirEntry, error) { return nodefs.ReadDir(dir) }

func (OS) MkdirAll(dir string, perm fs.FileMode) error { return nodeerrno.MkdirAll(dir, perm) }

func (OS) Append(key string, data []byte) (int64, error) {
	file, err := os.OpenFile(key, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return -1, err
	}
	defer func() { _ = file.Close() }()
	if _, err := file.Write(data); err != nil {
		return -1, err
	}
	// The file's size after the write locates the line on every platform; the file position after an O_APPEND write is not specified on all.
	info, err := file.Stat()
	if err != nil {
		return -1, nil
	}
	return info.Size(), nil
}

func (OS) Create(key string, exclusive bool, perm fs.FileMode) (io.WriteCloser, error) {
	mode := os.O_TRUNC
	if exclusive {
		mode = os.O_EXCL
	}
	file, err := os.OpenFile(key, os.O_CREATE|os.O_WRONLY|mode, perm)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (OS) Remove(key string) error { return os.Remove(key) }
