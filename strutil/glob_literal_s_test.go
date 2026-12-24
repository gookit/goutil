package strutil

import "testing"

func TestGlobMatchLiteralS(t *testing.T) {
	if GlobMatch("a/b", "aSb") || GlobMatch("aSb", "a/b") || GlobMatch("a/b", "a\x00b") {
		t.Fatal("a slash matched a literal character")
	}
	if !GlobMatch("a*b", "a/S/b") || !GlobMatch("a/b", "a/b") {
		t.Fatal("a wildcard or literal no longer matches a slash")
	}
}
