package ai

// Piggy local patch: the seam between AuthStorage and where its document is kept.

// AuthBackend keeps one credential document, the bytes of auth.json. AuthStorage parses, merges and caches it and holds the directory lock of
// the auth path around every read-modify-write, so a backend only reads and writes; it needs no lock of its own against other writers of this
// machine. The default backend is the file at the auth path.
type AuthBackend interface {
	// Revision identifies the stored version without reading it: a read whose revision is unchanged answers from the cache. ok false means it
	// cannot be told (there is no document), and the document is read anew.
	Revision() (revision AuthRevision, ok bool)
	// Read returns the document. An error that is fs.ErrNotExist means there is none.
	Read() ([]byte, error)
	// Write replaces the document.
	Write(data []byte) error
}

// AuthRevision identifies one version of a document; the zero value is none. A backend other than the file one sets Token.
type AuthRevision = fileRevision

var openAuthBackend = func(path string) AuthBackend { return fileAuthBackend(path) }

// SetAuthBackend replaces where the documents of auth paths are kept. open gets the auth path, which also still names the lock and a file that
// AuthStorage creates as {} when there is none. Call it before the first store is opened.
func SetAuthBackend(open func(path string) AuthBackend) { openAuthBackend = open }

// ReadAuthDocument reads the document of path without a store or a lock, for one-off reads.
func ReadAuthDocument(path string) ([]byte, error) { return openAuthBackend(path).Read() }

// WriteAuthDocument replaces the document of path without a store or a lock, for the start-up migration.
func WriteAuthDocument(path string, data []byte) error { return openAuthBackend(path).Write(data) }

// fileAuthBackend is the auth.json file.
type fileAuthBackend string

func (f fileAuthBackend) Revision() (AuthRevision, bool) { return fileRevisionOf(string(f)) }

func (f fileAuthBackend) Read() ([]byte, error) { return readAuthFile(string(f)) }

func (f fileAuthBackend) Write(data []byte) error { return writeAuthFile(string(f), data, 0o600) }

// document is the store's backend. A store built without NewAuthStorage has none set.
func (a *AuthStorage) document() AuthBackend {
	if a.backend != nil {
		return a.backend
	}
	return openAuthBackend(a.path)
}
