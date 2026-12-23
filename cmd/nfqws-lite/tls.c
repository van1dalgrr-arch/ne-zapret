#include <string.h>
#include <stdlib.h>

/*
 * tls_find_sni ищет SNI в TLS ClientHello.
 * SNI находится в расширении с типом 0x0000.
 */
char *tls_find_sni(const unsigned char *data, int data_len) {
    if (data_len < 5) return NULL;

    // Проверяем content type = 0x16 (handshake) и message type = 0x01 (ClientHello)
    if (data[0] != 0x16 || data[4] != 0x01) return NULL;

    // Пропускаем заголовок handshake (5 байт)
    int offset = 5;

    // Длина handshake сообщения (3 байта на offset 1-3)
    int handshake_len = (data[1] << 16) | (data[2] << 8) | data[3];
    offset += handshake_len;

    // Поле длины расширений
    if (offset + 2 > data_len) return NULL;

    int ext_len = (data[offset] << 8) | data[offset + 1];
    offset += 2;

    if (offset + ext_len > data_len) return NULL;

    // Парсим расширения
    int end = offset + ext_len;
    while (offset < end) {
        if (offset + 4 > end) break;

        int ext_type = (data[offset] << 8) | data[offset + 1];
        int ext_length = (data[offset + 2] << 8) | data[offset + 3];
        offset += 4;

        if (ext_type != 0x0000) {
            // Пропускаем не-SNI расширение
            if (offset + ext_length > end) break;
            offset += ext_length;
            continue;
        }

        // SNI расширение (тип 0x0000) - парсим имя сервера
        // Формат: list_len(2) + name_type(1) + name_len(2) + name
        if (offset + 5 > end) break;

        int name_type = data[offset + 2];
        if (name_type != 0x00) {
            // не host_name, пропускаем
            offset += ext_length;
            continue;
        }

        int name_len = (data[offset + 3] << 8) | data[offset + 4];
        offset += 5;

        if (offset + name_len > end) break;

        char *name = malloc(name_len + 1);
        if (name == NULL) return NULL;

        memcpy(name, data + offset, name_len);
        name[name_len] = '\0';
        return name;
    }

    return NULL;
}
