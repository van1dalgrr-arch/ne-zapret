package proxy

// parseSNI parses TLS ClientHello and extracts the Server Name Indication (SNI).
// SNI is found in the TLS extensions with type 0x0000.
func parseSNI(data []byte) string {
	if len(data) < 44 {
		return ""
	}

	// Verify content type (0x16 = handshake) and handshake type (0x01 = ClientHello)
	if data[0] != 0x16 || data[5] != 0x01 {
		return ""
	}

	// Skip fixed ClientHello fields: version(2) + random(32) + session_id length(1) + session_id
	off := 43

	// Skip session ID
	if off+1 > len(data) {
		return ""
	}
	off += 1 + int(data[off])

	// Skip cipher suites
	if off+2 > len(data) {
		return ""
	}
	cipherLen := int(data[off])<<8 | int(data[off+1])
	off += 2 + cipherLen

	// Skip compression methods
	if off+1 > len(data) {
		return ""
	}
	off += 1 + int(data[off])

	// Read extensions length
	if off+2 > len(data) {
		return ""
	}
	extLen := int(data[off])<<8 | int(data[off+1])
	off += 2

	if off+extLen > len(data) {
		return ""
	}

	end := off + extLen

	// Parse extensions, look for SNI (type 0x0000)
	for off+4 <= end {
		extType := int(data[off])<<8 | int(data[off+1])
		eLen := int(data[off+2])<<8 | int(data[off+3])
		off += 4

		if off+eLen > end {
			break
		}

		if extType == 0x0000 {
			// SNI extension found
			// Format: list_len(2) + name_type(1) + name_len(2) + name
			if eLen < 5 {
				return ""
			}
			if data[off+2] != 0x00 {
				return "" // name type must be 0x00 (host_name)
			}
			nameLen := int(data[off+3])<<8 | int(data[off+4])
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
