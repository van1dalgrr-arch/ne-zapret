#ifndef TLS_H
#define TLS_H

/*
 * tls_find_sni ищет Server Name Indication (SNI) в TLS ClientHello.
 * data    - указатель на начало буфера ClientHello
 * data_len - длина всего буфера в байтах
 * Возвращает строку с доменом (нужно free после использования),
 * или NULL если SNI не найден.
 */
char *tls_find_sni(const unsigned char *data, int data_len);

#endif
