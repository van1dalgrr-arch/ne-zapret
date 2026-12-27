#ifndef TLS_H
#define TLS_H

/*
 * tls_find_sni ищет SNI в TLS ClientHello.
 * data      — указатель на начало TLS-записи (content type 0x16)
 * len       — длина буфера в байтах
 * out       — буфер для результата (должен быть выделен вызывающим)
 * out_size  — размер буфера out
 * sni_start — (опционально) смещение начала имени в data
 * sni_end   — (опционально) смещение конца имени в data
 * Возвращает длину скопированного имени (>=0) или -1 при ошибке.
 */
int tls_find_sni(const unsigned char *data, size_t len,
                char *out, size_t out_size,
                size_t *sni_start, size_t *sni_end);

#endif
