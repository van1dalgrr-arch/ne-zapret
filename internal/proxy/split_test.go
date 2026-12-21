package proxy

import (
	"reflect"
	"testing"
)

func TestSplitClientHello(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03, 0x04, 0x05}
	parts := splitClientHello(data)

	if len(parts) != 2 {
		t.Fatalf("expected 2 parts, got %d", len(parts))
	}

	combined := append(parts[0], parts[1]...)
	if !reflect.DeepEqual(combined, data) {
		t.Errorf("parts don't match original: %v != %v", combined, data)
	}
}

func TestSplitClientHello_SingleByte(t *testing.T) {
	data := []byte{0x01}
	parts := splitClientHello(data)

	if len(parts) != 1 || parts[0][0] != 0x01 {
		t.Errorf("single byte should return single part")
	}
}

func TestSplitClientHello_Empty(t *testing.T) {
	parts := splitClientHello(nil)
	if len(parts) != 1 {
		t.Errorf("expected 1 part for empty input")
	}
}
