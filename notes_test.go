package main

import (
	"path/filepath"
	"testing"
)

func TestAddTagDeleteSave(t *testing.T) {
	p := filepath.Join(t.TempDir(), "n.json")
	s, _ := Open(p)
	s.Add("read book", []string{"Study"})
	s.Add("gym", nil)
	if got := s.WithTag("study"); len(got) != 1 || got[0].Title != "read book" {
		t.Fatalf("tag filter wrong: %v", got)
	}
	if !s.Delete(1) || s.Delete(99) {
		t.Fatal("delete behaved wrong")
	}
	if n := s.Add("new", nil); n.ID != 3 {
		t.Fatalf("expected id 3, got %d", n.ID)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(p)
	if err != nil || len(s2.Notes) != 2 {
		t.Fatalf("reload failed: %v %v", err, s2.Notes)
	}
}
