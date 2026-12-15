package cli

import (
	icodingagent "github.com/Pi-in-Go/PiG/internal/codingagent"
	"path/filepath"
	"testing"
)

func TestWithinFolderCoversTheFolderAndWhatIsBelowIt(t *testing.T) {
	root := filepath.Join(t.TempDir(), "proj")
	for dir, want := range map[string]bool{
		root:                                   true,
		filepath.Join(root, "sub", "deeper"):   true,
		filepath.Dir(root):                     false,
		root + "-other":                        false,
		filepath.Join(filepath.Dir(root), "x"): false,
	} {
		if got := withinFolder(dir, root); got != want {
			t.Errorf("withinFolder(%q, %q) = %v, want %v", dir, root, got, want)
		}
	}
}

func TestChildOutsideTheParentFolderTrustsOnlyWhatTheUserTrusted(t *testing.T) {
	agentDir := t.TempDir()
	store := icodingagent.NewProjectTrustStore(agentDir)
	trustedDir, refusedDir, unknownDir := filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b"), filepath.Join(t.TempDir(), "c")
	if err := store.Set(trustedDir, new(true)); err != nil {
		t.Fatal(err)
	}
	if err := store.Set(refusedDir, new(false)); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]bool{trustedDir: true, refusedDir: false, unknownDir: false} {
		saved, err := store.Get(dir)
		if got := err == nil && saved != nil && *saved; got != want {
			t.Errorf("%s: trusted %v, want %v", dir, got, want)
		}
	}
}
