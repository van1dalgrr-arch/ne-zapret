package sni

import (
	"encoding/binary"
	"fmt"
)

// ParseSNI извлекает Server Name Indication (SNI) из TLS ClientHello,
// переданного в виде одной TLS-записи (content type 0x16, handshake type 0x01).
// Возвращает домен или пустую строку, если SNI не найден или данные невалидны.
//
// Используется как публичная обёртка; основная логика — в internal/proxy.
func ParseSNI(data []byte) string {
	if len(data) < 44 {
		return ""
	}
	if data[0] != 0x16 || data[5] != 0x01 {
		return ""
	}

	off := 43 // TLS-заголовок(5) + handshake-заголовок(4) + version(2) + random(32)

	// session_id: 1 байт длины + данные
	if off+1 > len(data) {
		return ""
	}
	off += 1 + int(data[off])

	// cipher_suites: 2 байта длины + данные
	if off+2 > len(data) {
		return ""
	}
	cipherLen := int(binary.BigEndian.Uint16(data[off:]))
	off += 2 + cipherLen

	// compression_methods: 1 байт длины + данные
	if off+1 > len(data) {
		return ""
	}
	off += 1 + int(data[off])

	// extensions length
	if off+2 > len(data) {
		return ""
	}
	extLen := int(binary.BigEndian.Uint16(data[off:]))
	off += 2
	if off+extLen > len(data) {
		return ""
	}

	end := off + extLen
	for off+4 <= end {
		extType := int(binary.BigEndian.Uint16(data[off:]))
		eLen := int(binary.BigEndian.Uint16(data[off+2:]))
		off += 4
		if off+eLen > end {
			break
		}
		if extType == 0x0000 { // server_name
			if eLen < 5 {
				return ""
			}
			if data[off+2] != 0x00 { // name_type must be host_name
				return ""
			}
			nameLen := int(binary.BigEndian.Uint16(data[off+3:]))
			start := off + 5
			if start+nameLen > len(data) {
				return ""
			}
			return string(data[start : start+nameLen])
		}
		off += eLen
	}
	return ""
}

// Describe — удобная обёртка: возвращает домен или ошибку с описанием.
func Describe(data []byte) (string, error) {
	sni := ParseSNI(data)
	if sni == "" {
		return "", fmt.Errorf("SNI not found in ClientHello")
	}
	return sni, nil
}
