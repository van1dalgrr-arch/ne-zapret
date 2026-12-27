package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "state.json") // вложенная директория

	s := &State{PID: 1234, Running: true}
	if err := Save(path, s); err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got.PID != 1234 || !got.Running {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
}

func TestLoad_NotExist(t *testing.T) {
	s, err := Load("/nonexistent/dir/state.json")
	if err != nil {
		t.Fatalf("load missing should not error: %v", err)
	}
	if s == nil || s.Running {
		t.Fatalf("expected zero state, got %+v", s)
	}
}

func TestSaveCreatesDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "c.json")
	if err := Save(path, &State{PID: 1, Running: true}); err != nil {
		t.Fatalf("save should create dirs: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file not created: %v", err)
	}
}
