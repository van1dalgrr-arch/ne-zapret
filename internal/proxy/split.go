package proxy

// делит на две части client сообщение на две части для обхода DPI
func splitClientHello(data []byte) [][]byte {
	if len(data) < 2 {
		return [][]byte{data}
	}

	mid := len(data) / 2

	part1 := make([]byte, mid)
	copy(part1, data[:mid])

	part2 := make([]byte, len(data)-mid)
	copy(part2, data[mid:])

	return [][]byte{part1, part2}
}
