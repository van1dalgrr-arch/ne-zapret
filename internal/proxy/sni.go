package proxy

// parseSNI parses TLS ClientHello and extracts the Server Name Indication (SNI).
// SNI is found in the TLS extensions with type 0x0000.
func parseSNI(data []byte) string {
	if len(data) < 5 {
		return ""
	}

	// Verify handshake content type (0x16) and message type (0x01 = ClientHello)
	if data[0] != 0x16 || data[4] != 0x01 {
		return ""
	}

	// Skip handshake header (5 bytes: type + 3-byte length + message type)
	// and find extensions section
	offset := 5

	// Find "length" of handshake messages (3 bytes at offset 1-3)
	handshakeLen := int(data[1])<<16 | int(data[2])<<8 | int(data[3])
	// Skip to end of handshake messages
	offset += handshakeLen

	// Now we should be at the extensions length field
	if offset+2 > len(data) {
		return ""
	}

	extLen := int(data[offset])<<8 | int(data[offset+1])
	offset += 2

	if offset+extLen > len(data) {
		return ""
	}

	// Parse extensions
	end := offset + extLen
	for offset < end {
		if offset+4 > len(data) {
			break
		}
		extType := int(data[offset])<<8 | int(data[offset+1])
		extLen := int(data[offset+2])<<8 | int(data[offset+3])
		offset += 4

		if extType != 0x0000 {
			// Skip this extension
			if offset+extLen > end {
				break
			}
			offset += extLen
			continue
		}

		// SNI extension (type 0x0000) - parse server name
		if offset+2 > len(data) {
			break
		}
		nameLen := int(data[offset])<<8 | int(data[offset+1])
		offset += 2

		if offset+nameLen > len(data) {
			break
		}
		name := string(data[offset : offset+nameLen])
		return name
	}

	return ""
}
