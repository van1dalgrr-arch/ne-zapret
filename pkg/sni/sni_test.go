package sni

import (
	"os"
	"path/filepath"
	"testing"
)

func loadTestData(t *testing.T, name string) []byte {
	t.Helper()
	p := filepath.Join("..", "..", "testdata", name)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return data
}

func TestParseSNI_File(t *testing.T) {
	data := loadTestData(t, "client_hello_sni.bin")
	got := ParseSNI(data)
	if got != "example.com" {
		t.Fatalf("expected example.com, got %q", got)
	}
}

func TestParseSNI_File_Other(t *testing.T) {
	data := loadTestData(t, "client_hello.bin")
	if len(data) == 0 {
		t.Skip("empty client_hello.bin")
	}
	// Должен либо вернуть домен, либо пустую строку, но не паниковать.
	_ = ParseSNI(data)
}

func TestDescribe(t *testing.T) {
	data := loadTestData(t, "client_hello_sni.bin")
	sni, err := Describe(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sni != "example.com" {
		t.Fatalf("expected example.com, got %q", sni)
	}
}

func TestDescribe_Empty(t *testing.T) {
	if _, err := Describe([]byte{0x16, 0x03, 0x03}); err == nil {
		t.Fatal("expected error for truncated data")
	}
}
