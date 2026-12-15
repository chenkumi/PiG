package codingagent

import (
	"path/filepath"
	"testing"
)

// pig additive (local patch): PIG_USE_PI_DIRS=2 selects ~/.mpgo/agent and .mpgo.
func TestMpgoDirs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PIG_USE_PI_DIRS", "2")
	t.Setenv("MPGO_CODING_AGENT_DIR", "")
	t.Setenv("PIG_CODING_AGENT_DIR", filepath.Join(home, "ignored"))
	if got := ConfigDirName(); got != ".mpgo" {
		t.Errorf("project folder %q", got)
	}
	if got, want := AgentDir(), filepath.Join(home, ".mpgo", "agent"); got != want {
		t.Errorf("agent directory %q, want %q", got, want)
	}
	t.Setenv("MPGO_CODING_AGENT_DIR", filepath.Join(home, "elsewhere"))
	if got, want := AgentDir(), filepath.Join(home, "elsewhere"); got != want {
		t.Errorf("agent directory %q, want %q", got, want)
	}
	if got := ProjectConfigDir("p"); got != filepath.Join("p", ".mpgo") {
		t.Errorf("project config dir %q", got)
	}
}
