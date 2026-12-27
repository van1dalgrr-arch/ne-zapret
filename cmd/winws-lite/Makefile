CC ?= x86_64-w64-mingw32-gcc
CFLAGS ?= -O2 -Wall -Wextra
LDFLAGS ?= -lws2_32

TARGET = winws-lite.exe
SRCS = windivert.c tls.c
HDRS = tls.h windivert.h

$(TARGET): $(SRCS) $(HDRS)
	$(CC) $(CFLAGS) -o $(TARGET) $(SRCS) $(LDFLAGS)

clean:
	rm -f $(TARGET)

.PHONY: clean
