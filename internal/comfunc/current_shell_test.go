package comfunc

import (
	"testing"
)

// in-package test to reset the cache, so it cannot import the assert package.
func TestCurrentShell_DotInPath(t *testing.T) {
	old := curShellCache
	defer func() { curShellCache = old }()
	t.Setenv("GOPROCESS", "")

	for _, tt := range []struct{ env, path, name string }{
		{"/nix/store/abc-zsh-5.9/bin/zsh", "/nix/store/abc-zsh-5.9/bin/zsh", "zsh"},
		{"/home/john.doe/bin/fish", "/home/john.doe/bin/fish", "fish"},
		{"/bin/bash", "/bin/bash", "bash"},
		{"/usr/bin/bash.exe", "/usr/bin/bash", "bash"},
		{"/usr/bin/BASH.EXE", "/usr/bin/BASH", "BASH"},
	} {
		t.Setenv("SHELL", tt.env)

		curShellCache = ""
		if got := CurrentShell(false); got != tt.path {
			t.Errorf("SHELL=%s: got path %q, want %q", tt.env, got, tt.path)
		}
		if got := CurrentShell(true); got != tt.name {
			t.Errorf("SHELL=%s: got name %q, want %q", tt.env, got, tt.name)
		}
	}
}
