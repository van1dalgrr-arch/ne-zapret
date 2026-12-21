package proxy

import "testing"

var testClientHelloWithSNI = []byte{
	0x16, 0x03, 0x03, // ContentType=handshake, Version=TLS1.2
	0x00, 0x3d, // Length=61
	0x01,             // HandshakeType=ClientHello
	0x00, 0x00, 0x39, // HandshakeLength=57
	0x03, 0x03, // Version=TLS1.2
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // Random (8/32)
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00,       // SessionID length=0
	0x00, 0x00, // CipherSuites length=0
	0x00,       // CompressionMethods length=0
	0x00, 0x11, // Extensions length=17
	0x00, 0x00, // Extension type=0x0000 (SNI)
	0x00, 0x0f, // Extension length=15
	0x00, 0x0b, // Name length=11
	'e', 'x', 'a', 'm', 'p', 'l', 'e', '.', 'c', 'o', 'm', // "example.com"
}

func TestParseSNI(t *testing.T) {
	sni := parseSNI(testClientHelloWithSNI)
	if sni != "example.com" {
		t.Errorf("expected example.com, got %q", sni)
	}
}

func TestParseSNI_Empty(t *testing.T) {
	if sni := parseSNI(nil); sni != "" {
		t.Errorf("expected empty, got %q", sni)
	}
}

func TestParseSNI_NoSNI(t *testing.T) {
	data := []byte{0x16, 0x03, 0x03, 0x00, 0x01, 0x01}
	if sni := parseSNI(data); sni != "" {
		t.Errorf("expected empty, got %q", sni)
	}
}
