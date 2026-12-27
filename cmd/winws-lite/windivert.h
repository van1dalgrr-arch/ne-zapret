#ifndef WINDIVERT_H
#define WINDIVERT_H

#include <windows.h>

typedef HANDLE (*WinDivertOpen_t)(const char *filter, int layer, int priority, unsigned long flags);
typedef BOOL (*WinDivertRecv_t)(HANDLE h, void *pkt, unsigned int len, unsigned int *read);
typedef BOOL (*WinDivertSend_t)(HANDLE h, void *pkt, unsigned int len, unsigned int *send);
typedef BOOL (*WinDivertClose_t)(HANDLE h);

typedef struct {
    HMODULE dll;
    WinDivertOpen_t Open;
    WinDivertRecv_t Recv;
    WinDivertSend_t Send;
    WinDivertClose_t Close;
} WinDivertAPI;

#endif
