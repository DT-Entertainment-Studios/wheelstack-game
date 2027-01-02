package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveStaticDir(t *testing.T) {
	dir := t.TempDir()

	if got, err := resolveStaticDir(""); err != nil || got != defaultStaticDir {
		t.Fatalf("resolveStaticDir(\"\") = %q, %v, want %q, nil", got, err, defaultStaticDir)
	}
	if got, err := resolveStaticDir(" \t\n"); err != nil || got != defaultStaticDir {
		t.Fatalf("resolveStaticDir(whitespace) = %q, %v, want %q, nil", got, err, defaultStaticDir)
	}
	if got, err := resolveStaticDir(dir); err != nil || got != dir {
		t.Fatalf("resolveStaticDir(%q) = %q, %v, want %q, nil", dir, got, err, dir)
	}
	if got, err := resolveStaticDir("  " + dir + "  "); err != nil || got != dir {
		t.Fatalf("resolveStaticDir(spaced %q) = %q, %v, want %q, nil", dir, got, err, dir)
	}
	if _, err := resolveStaticDir(filepath.Join(dir, "does-not-exist")); err == nil {
		t.Fatal("resolveStaticDir(missing) returned nil error, want error")
	}

	filePath := filepath.Join(dir, "regular-file")
	if err := os.WriteFile(filePath, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := resolveStaticDir(filePath); err == nil {
		t.Fatal("resolveStaticDir(regular file) returned nil error, want error")
	}
}
