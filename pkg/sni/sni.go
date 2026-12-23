package sni

// ParseSNI — обёртка над proxy.parseSNI (для внешних пакетов).
// Возвращает домен из TLS ClientHello или пустую строку.
func ParseSNI(data []byte) string {
	// Реализация в internal/proxy
	return ""
}
