package editor

import "testing"

func TestDocumentUndoRedo(t *testing.T) {
	doc := NewDocument("one")
	doc.SetText("two")
	doc.SetText("three")

	if !doc.Undo() || doc.Text() != "two" {
		t.Fatalf("first undo = %q", doc.Text())
	}
	if !doc.Undo() || doc.Text() != "one" {
		t.Fatalf("second undo = %q", doc.Text())
	}
	if !doc.Redo() || doc.Text() != "two" {
		t.Fatalf("redo = %q", doc.Text())
	}
}

func TestSetTextClearsRedoHistory(t *testing.T) {
	doc := NewDocument("a")
	doc.SetText("b")
	doc.Undo()
	doc.SetText("c")
	if doc.Redo() {
		t.Fatal("redo should be unavailable after a new edit")
	}
	if doc.Text() != "c" {
		t.Fatalf("text = %q, want c", doc.Text())
	}
}
