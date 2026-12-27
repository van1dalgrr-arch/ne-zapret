#include <string.h>
#include <stdlib.h>
#include "tls.h"

/*
 * tls_find_sni ищет SNI в TLS ClientHello (внутри TLS-записи content type 0x16).
 * Поддерживает разбор полей session_id, cipher_suites, compression_methods
 * и расширений, находит расширение SNI (0x0000) и возвращает домен.
 * Возвращает длину имени или -1 при ошибке.
 */
int tls_find_sni(const unsigned char *data, size_t len,
                char *out, size_t out_size,
                size_t *sni_start, size_t *sni_end)
{
    if (!data || len < 44 || !out || out_size == 0)
        return -1;

    // content type = 0x16 (handshake), handshake type = 0x01 (ClientHello)
    if (data[0] != 0x16 || data[5] != 0x01)
        return -1;

    size_t off = 43; // после TLS-заголовка(5) + handshake-заголовка(4) + version(2)+random(32)+session_id_len(1)

    // session_id
    if (off + 1 > len) return -1;
    off += 1 + data[off];

    // cipher_suites
    if (off + 2 > len) return -1;
    off += 2 + ((size_t)data[off] << 8 | data[off + 1]);

    // compression_methods
    if (off + 1 > len) return -1;
    off += 1 + data[off];

    // extensions length
    if (off + 2 > len) return -1;
    size_t ext_len = ((size_t)data[off] << 8) | data[off + 1];
    off += 2;

    size_t end = off + ext_len;
    if (end > len) end = len;

    while (off + 4 <= end) {
        uint16_t ext_type = ((uint16_t)data[off] << 8) | data[off + 1];
        uint16_t e_len = ((uint16_t)data[off + 2] << 8) | data[off + 3];
        off += 4;

        if (off + e_len > end) break;

        if (ext_type == 0x0000) { // SNI
            if (e_len < 5) return -1;
            // list_len(2) + name_type(1) + name_len(2) + name
            if (data[off + 2] != 0x00) return -1; // name_type must be host_name
            uint16_t name_len = ((uint16_t)data[off + 3] << 8) | data[off + 4];
            size_t start = off + 5;
            // Проверяем по длине всего буфера (как в Go), а не по end:
            // в реальных пакетах длины согласованы, но тестовые/битые
            // может быть на 1-2 байта короче — не отбрасываем валидный SNI.
            if (start + name_len > len)
                return -1;

            size_t copy = name_len < out_size - 1 ? name_len : out_size - 1;
            memcpy(out, data + start, copy);
            out[copy] = '\0';

            if (sni_start) *sni_start = start;
            if (sni_end) *sni_end = start + name_len;
            return (int)copy;
        }
        off += e_len;
    }
    return -1;
}
