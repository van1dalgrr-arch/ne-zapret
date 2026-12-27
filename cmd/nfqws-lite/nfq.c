// nfq.c - Linux DPI-демон (NFQUEUE)
// Читает пакеты из NFQUEUE, ищет SNI в TLS ClientHello,
// блокирует пакеты если домен в списке hosts.txt
// + graceful shutdown по SIGINT/SIGTERM
// + логирование заблокированных доменов

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <signal.h>
#include <unistd.h>
#include <netinet/ip.h>
#include <netinet/tcp.h>
#include <libnetfilter_queue/libnetfilter_queue.h>
#include "tls.h"

// список доменов для блокировки (обход DPI)
#define MAX_DOMAINS 10000
static char *HOSTS[MAX_DOMAINS];
static int HOSTS_COUNT = 0;

// Флаг остановки для graceful shutdown
volatile sig_atomic_t running = 1;

// Обработчик сигналов (SIGINT/SIGTERM) — завершает цикл
static void signal_handler(int sig)
{
    (void)sig;
    running = 0;
}

// загружает домены из файла по указанному пути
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
        // пропускаем ведущие пробелы и табуляцию
        while (*p == ' ' || *p == '\t')
            p++;

        size_t n = strlen(p);
        // обрезаем завершающие пробелы, табуляцию, CR, LF
        while (n > 0 && (p[n - 1] == '\n' || p[n - 1] == '\r' || p[n - 1] == ' ' || p[n - 1] == '\t'))
            n--;
        p[n] = '\0';

        // пропускаем пустые строки и комментарии (начинаются с #)
        if (n == 0 || p[0] == '#')
            continue;

        // сохраняем домен в массив
        if (HOSTS_COUNT < MAX_DOMAINS)
        {
            HOSTS[HOSTS_COUNT] = strdup(p);
            if (HOSTS[HOSTS_COUNT] == NULL)
            {
                perror("strdup");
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

// проверяет, есть ли домен в списке блокировки
// поддерживает поддомены: example.com блокирует sub.example.com
static int is_blocked(const char *sni)
{
    if (!sni || !*sni)
        return 0;

    for (int i = 0; i < HOSTS_COUNT; i++)
    {
        if (strcmp(sni, HOSTS[i]) == 0)
            return 1;

        size_t s1 = strlen(sni);
        size_t b1 = strlen(HOSTS[i]);
        // проверка поддомена: sni заканчивается на .HOSTS[i]
        if (s1 > b1 && sni[s1 - b1 - 1] == '.' && strcmp(sni + s1 - b1, HOSTS[i]) == 0)
            return 1;
    }
    return 0;
}

// ищет SNI в TLS ClientHello (реализовано в tls.c)
// data  - указатель на начало ClientHello
// data_len - длина буфера в байтах
// Возвращает строку с доменом (нужно free после использования), или NULL если не найден
extern char *tls_find_sni(const unsigned char *data, int data_len);

// callback NFQUEUE: вызывается ядром для каждого пакета в очереди
static int cb(struct nfq_q_handle *qh, struct nfgenmsg *nfmsg,
              struct nfq_data *nfa, void *unused)
{
    unsigned char *packet;
    int ret = nfq_get_payload(nfa, &packet);
    if (ret <= 0)
        return nfq_set_verdict(qh, 0, NF_ACCEPT, 0, NULL);

    // пропускаем не-TLS или не ClientHello пакеты
    if (ret < 40 || packet[0] != 0x16 || packet[4] != 0x01)
        return nfq_set_verdict(qh, 0, NF_ACCEPT, 0, NULL);

    // извлекаем SNI из ClientHello
    char *sni = tls_find_sni(packet, ret);
    if (sni)
    {
        if (is_blocked(sni))
        {
            fprintf(stderr, "BLOCKED: %s\n", sni);
            free(sni);
            // блокируем пакет
            return nfq_set_verdict(qh, 0, NF_DROP, 0, NULL);
        }
        free(sni);
    }

    // пропускаем пакет дальше
    return nfq_set_verdict(qh, 0, NF_ACCEPT, 0, NULL);
}

// точка входа: инициализация NFQUEUE и цикл обработки пакетов
int main(int argc, char **argv)
{
    const char *hosts_path = "/etc/ne-zapret/hosts.txt";
    if (argc > 1)
        hosts_path = argv[1];

    // загружаем список доменов для блокировки
    if (load_hosts(hosts_path) != 0)
    {
        fprintf(stderr, "failed to load hosts from %s\n", hosts_path);
        return 1;
    }

    // регистрируем обработчики сигналов для graceful shutdown
    signal(SIGINT, signal_handler);
    signal(SIGTERM, signal_handler);

    // открываем соединение с NFQUEUE
    struct nfq_handle *h = nfq_open();
    if (!h)
    {
        perror("nfq_open");
        return 1;
    }

    // отвязываемся от протокола IP и привязываемся заново
    if (nfq_unbind_pf(h, AF_INET) < 0)
    {
        perror("nfq_unbind_pf");
        nfq_close(h);
        return 1;
    }

    if (nfq_bind_pf(h, AF_INET) < 0)
    {
        perror("nfq_bind_pf");
        nfq_close(h);
        return 1;
    }

    // создаём очередь №0 с callback cb
    struct nfq_q_handle *qh = nfq_create_queue(h, 0, &cb, NULL);
    if (!qh)
    {
        perror("nfq_create_queue");
        nfq_close(h);
        return 1;
    }

    // режим копирования полного пакета
    if (nfq_set_mode(qh, NFQNL_COPY_PACKET, 0xffff) < 0)
    {
        perror("nfq_set_mode");
        nfq_destroy_queue(qh);
        nfq_close(h);
        return 1;
    }

    int fd = nfq_fd(h);
    char buf[4096];

    // главный цикл: читаем пакеты из NFQUEUE и обрабатываем
    // (выход при SIGINT/SIGTERM через флаг running)
    while (running)
    {
        ssize_t rv = recv(fd, buf, sizeof(buf), 0);
        if (rv >= 0)
            nfq_handle_packet(h, buf, rv);
    }

    // очистка при остановке
    fprintf(stderr, "останавливаем nfqws-lite...\n");
    nfq_destroy_queue(qh);
    nfq_close(h);
    return 0;
}
