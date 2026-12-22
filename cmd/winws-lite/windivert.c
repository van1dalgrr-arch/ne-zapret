// windivert.c — Windows DPI-bypass демон (WinDivert)
// Перехватывает исходящие TCP 443 пакеты, ищет SNI в ClientHello,
// если домен в списке блокировки — дропает или сплитит пакет для обхода DPI
//
// Сборка (MinGW):
//   x86_64-w64-mingw32-gcc -O2 -Wall -Wextra -o winws-lite.exe windivert.c -lws2_32
//
// Запуск:
//   winws-lite.exe [путь_к_hosts.txt]

#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdint.h>

// ==================== WinDivert API (динамическая загрузка) ====================
// Подгружаем WinDivert.dll через LoadLibrary, чтобы не зависеть от импортной библиотеки
typedef HANDLE (*WinDivertOpen_t)(const char *filter, int layer, int priority, unsigned long flags);
typedef BOOL   (*WinDivertRecv_t)(HANDLE h, void *pkt, unsigned int len, unsigned int *read);
typedef BOOL   (*WinDivertSend_t)(HANDLE h, void *pkt, unsigned int len, unsigned int *send);
typedef BOOL   (*WinDivertClose_t)(HANDLE h);

typedef struct
{
    HMODULE      dll;
    WinDivertOpen_t  Open;
    WinDivertRecv_t  Recv;
    WinDivertSend_t  Send;
    WinDivertClose_t Close;
} WinDivertAPI;

static WinDivertAPI g_wd;

// Загружает WinDivert.dll и получает адреса всех четырёх функций
static int wd_load(void)
{
    g_wd.dll = LoadLibraryA("WinDivert.dll");
    if (!g_wd.dll)
    {
        fprintf(stderr, "WinDivert.dll not found\n");
        return -1;
    }

    g_wd.Open  = (WinDivertOpen_t )GetProcAddress(g_wd.dll, "WinDivertOpen");
    g_wd.Recv  = (WinDivertRecv_t )GetProcAddress(g_wd.dll, "WinDivertRecv");
    g_wd.Send  = (WinDivertSend_t )GetProcAddress(g_wd.dll, "WinDivertSend");
    g_wd.Close = (WinDivertClose_t)GetProcAddress(g_wd.dll, "WinDivertClose");

    if (!g_wd.Open || !g_wd.Recv || !g_wd.Send || !g_wd.Close)
    {
        fprintf(stderr, "WinDivert symbols missing\n");
        return -1;
    }
    return 0;
}

// Освобождает WinDivert.dll
static void wd_free(void)
{
    if (g_wd.dll)
        FreeLibrary(g_wd.dll);
}

// ==================== СПИСОК ДОМЕНОВ ====================
#define MAX_DOMAINS 10000
static char *HOSTS[MAX_DOMAINS];
static int   HOSTS_COUNT = 0;

// Загружает домены из файла по указанному пути.
// Каждая строка — один домен. Пустые строки и комментарии (#) пропускаются.
static int load_hosts(const char *path)
{
    FILE *f = fopen(path, "r");
    if (!f)
    {
        perror("fopen hosts");
        return -1;
    }

    char line[256];
    while (fgets(line, sizeof(line), f) && HOSTS_COUNT < MAX_DOMAINS)
    {
        char *p = line;

        // Пропускаем ведущие пробелы и табуляцию
        while (*p == ' ' || *p == '\t')
            p++;

        size_t n = strlen(p);

        // Обрезаем завершающие пробелы, табуляцию, CR, LF
        while (n > 0 &&
               (p[n - 1] == '\n' || p[n - 1] == '\r' ||
                p[n - 1] == ' '  || p[n - 1] == '\t'))
        {
            n--;
        }
        p[n] = '\0';

        // Пропускаем пустые строки и комментарии (начинаются с '#')
        if (n == 0 || p[0] == '#')
            continue;

        // Сохраняем домен в массив
        if (HOSTS_COUNT < MAX_DOMAINS)
        {
            HOSTS[HOSTS_COUNT] = _strdup(p);
            if (HOSTS[HOSTS_COUNT] == NULL)
            {
                perror("_strdup");
                fclose(f);
                return -1;
            }
            HOSTS_COUNT++;
        }
    }

    fclose(f);
    printf("loaded %d hosts from %s\n", HOSTS_COUNT, path);
    return 0;
}

// Проверяет, есть ли SNI-домен в списке блокировки.
// Поддерживает поддомены: example.com блокирует и sub.example.com.
static int is_blocked(const char *sni)
{
    if (!sni || !*sni)
        return 0;

    for (int i = 0; i < HOSTS_COUNT; i++)
    {
        // Точное совпадение
        if (strcmp(sni, HOSTS[i]) == 0)
            return 1;

        // Поддомен: sni заканчивается на .HOSTS[i]
        size_t sl = strlen(sni);
        size_t bl = strlen(HOSTS[i]);
        if (sl > bl && sni[sl - bl - 1] == '.' &&
            strcmp(sni + sl - bl, HOSTS[i]) == 0)
        {
            return 1;
        }
    }
    return 0;
}

// ==================== TLS SNI ====================
// Извлекает SNI из TLS ClientHello.
// data      — указатель на начало TLS-записи ClientHello
// len       — длина буфера в байтах
// out       — буфер для результата (должен быть выделен вызывающим)
// out_size  — размер буфера out
// sni_start — смещение начала SNI в data (опционально)
// sni_end   — смещение конца SNI в data (опционально)
// Возвращает длину скопированного имени или -1 при ошибке.
static int tls_find_sni(const unsigned char *data, size_t len,
                        char *out, size_t out_size,
                        size_t *sni_start, size_t *sni_end)
{
    if (len < 44)
        return -1;

    // TLS ContentType = 0x16 (handshake), HandshakeType = 0x01 (ClientHello)
    if (data[0] != 0x16 || data[5] != 0x01)
        return -1;

    size_t off = 43; // смещение до начала расширений

    // Пропускаем session_id (1 байт длина + данные)
    if (off + 1 > len)
        return -1;
    off += 1 + data[off];

    // Пропускаем cipher_suites (2 байта длина + данные)
    if (off + 2 > len)
        return -1;
    off += 2 + ((size_t)data[off] << 8 | data[off + 1]);

    // Пропускаем compression_methods (1 байт длина + данные)
    if (off + 1 > len)
        return -1;
    off += 1 + data[off];

    // Читаем длину расширений (2 байта)
    if (off + 2 > len)
        return -1;
    size_t ext_len = ((size_t)data[off] << 8) | data[off + 1];
    off += 2;

    size_t end = off + ext_len;
    if (end > len)
        end = len;

    // Перебираем расширения, ищем тип 0x0000 (SNI)
    while (off + 4 <= end)
    {
        uint16_t ext_type = ((uint16_t)data[off] << 8) | data[off + 1];
        uint16_t e_len    = ((uint16_t)data[off + 2] << 8) | data[off + 3];
        off += 4;

        if (off + e_len > end)
            break;

        if (ext_type == 0x0000)
        {
            // SNI расширение найдено
            if (e_len < 5)
                return -1;
            if (data[off + 2] != 0x00) // тип имени сервера должен быть 0x00 (host_name)
                return -1;

            uint16_t name_len = ((uint16_t)data[off + 3] << 8) | data[off + 4];
            size_t start = off + 5;
            if (start + name_len > len)
                return -1;

            size_t copy = name_len < out_size - 1 ? name_len : out_size - 1;
            memcpy(out, data + start, copy);
            out[copy] = '\0';

            if (sni_start)
                *sni_start = start;
            if (sni_end)
                *sni_end = start + name_len;
            return (int)copy;
        }
        off += e_len;
    }
    return -1;
}

// ==================== SPLIT CLIENTHELLO ====================
// Определяет точку разрыва ClientHello для обхода DPI.
// Возвращает 1 если split применим (заполняет cut_pos), 0 — иначе.
// Разрываем перед началом SNI — первая часть уходит отдельным пакетом,
// вторая — после задержки, чтобы DPI не собрал ClientHello целиком.
static int split_client_hello(const unsigned char *data, size_t len,
                              size_t *cut_pos)
{
    char sni[256];
    size_t sni_start = 0, sni_end = 0;
    int n = tls_find_sni(data, len, sni, sizeof(sni), &sni_start, &sni_end);
    if (n <= 0)
        return 0;

    if (sni_start > 44 && sni_start < len)
    {
        *cut_pos = sni_start;
        return 1;
    }

    // Fallback: режем на 43-м байте (после фиксированного заголовка ClientHello)
    if (len > 43)
    {
        *cut_pos = 43;
        return 1;
    }
    return 0;
}

// ==================== MAIN ====================
int main(int argc, char **argv)
{
    const char *hosts_path = "configs/hosts.txt";
    if (argc > 1)
        hosts_path = argv[1];

    // Загружаем список доменов для блокировки
    if (load_hosts(hosts_path) < 0)
    {
        fprintf(stderr, "warning: no hosts list, accepting all\n");
    }

    // Загружаем WinDivert.dll
    if (wd_load() < 0)
        return 1;

    // Фильтр: только исходящие TCP пакеты на порт 443 (HTTPS)
    const char *filter = "outbound and tcp and tcp.DstPort == 443";
    HANDLE h = g_wd.Open(filter, 0 /* WINDIVERT_LAYER_NETWORK */, 0, 0);
    if (h == INVALID_HANDLE_VALUE)
    {
        fprintf(stderr, "WinDivertOpen failed: %lu\n", GetLastError());
        wd_free();
        return 2;
    }

    printf("winws-lite listening on WinDivert (Ctrl+C to stop)\n");

    unsigned char pkt[65535];
    unsigned int read_len;

    // Главный цикл: принимаем пакеты из WinDivert и обрабатываем
    while (g_wd.Recv(h, pkt, sizeof(pkt), &read_len))
    {
        if (read_len < 40)
        {
            g_wd.Send(h, pkt, read_len, NULL);
            continue;
        }

        // Парсим IP-заголовок
        int ip_hdr = (pkt[0] & 0x0F) * 4;
        if (ip_hdr < 20 || read_len < (unsigned)(ip_hdr + 20))
        {
            g_wd.Send(h, pkt, read_len, NULL);
            continue;
        }

        // Парсим TCP-заголовок
        unsigned char *tcp = pkt + ip_hdr;
        int tcp_hdr = ((tcp[12] >> 4) & 0x0F) * 4;
        if (tcp_hdr < 20 || read_len < (unsigned)(ip_hdr + tcp_hdr))
        {
            g_wd.Send(h, pkt, read_len, NULL);
            continue;
        }

        // Извлекаем TCP payload
        unsigned char *payload = tcp + tcp_hdr;
        int payload_len = read_len - ip_hdr - tcp_hdr;
        if (payload_len <= 0)
        {
            g_wd.Send(h, pkt, read_len, NULL);
            continue;
        }

        // Ищем SNI в TLS ClientHello
        char sni[256];
        size_t sni_start = 0, sni_end = 0;
        int n = tls_find_sni(payload, payload_len, sni, sizeof(sni),
                             &sni_start, &sni_end);
        if (n > 0)
        {
            printf("SNI: %s\n", sni);

            if (is_blocked(sni))
            {
                printf("  -> BLOCKED domain\n");

                size_t cut = 0;
                if (split_client_hello(payload, payload_len, &cut))
                {
                    printf("  -> split at %zu\n", cut);

                    // Разбиваем на два пакета для обхода DPI:
                    // часть 1 — до точки разрыва, часть 2 — остаток.
                    // Отправляем обе части с задержкой между ними.
                    // TODO: реальная отправка двух пакетов через WinDivertSend
                    //       с пересчётом контрольных сумм TCP/IP.
                }
            }
        }

        // Пропускаем пакет как есть (пока без реального сплита)
        g_wd.Send(h, pkt, read_len, NULL);
    }

    g_wd.Close(h);
    wd_free();
    return 0;
}
