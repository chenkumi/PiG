package cli

import (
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
