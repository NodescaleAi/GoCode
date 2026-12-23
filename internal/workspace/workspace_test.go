package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateReadAndWriteFile(t *testing.T) {
	root := t.TempDir()
	ws, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}

	if err := ws.CreateFile("src/main.go"); err != nil {
		t.Fatal(err)
	}
	want := []byte("package main\n")
	if err := ws.WriteFile("src/main.go", want); err != nil {
		t.Fatal(err)
	}

	got, err := ws.ReadFile("src/main.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("ReadFile() = %q, want %q", got, want)
	}
}

func TestRejectPathTraversal(t *testing.T) {
	root := t.TempDir()
	ws, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}

	if err := ws.WriteFile("../outside.txt", []byte("no")); err == nil {
		t.Fatal("expected traversal path to be rejected")
	}
}

func TestListWorkspace(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "folder"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	ws, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := ws.List(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("List() returned %d entries, want 2", len(entries))
	}
	if !entries[0].IsDir {
		t.Fatal("expected directories to be listed before files")
	}
}
