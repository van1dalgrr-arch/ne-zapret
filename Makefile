# ne-zapret — сборка и запуск
#
# Go-часть:
#   make build        — собрать все Go-бинари в dist/
#   make test         — запустить тесты
#   make run-proxy    — собрать и запустить tpws-lite (TCP :8080)
#
# C-демоны (нужны зависимости ОС):
#   make build-linux  — nfqws-lite (нужен libnetfilter_queue-dev)
#   make build-win    — winws-lite.exe (нужен MinGW, на Linux/macOS)
#
# macOS: скрипты в scripts/ (start-macos.sh / stop-macos.sh)
# Windows: scripts/start-windows.bat / stop-windows.bat

BINARY := dist
BIN := tpws-lite

.PHONY: all build test build-linux build-win run clean cross

all: build

build:
	@mkdir -p $(BINARY)
	go build -o $(BINARY)/zapret-lite ./cmd/zapret-lite/
	go build -o $(BINARY)/tpws-lite ./cmd/tpws-lite/
	@echo "Built Go binaries into $(BINARY)/"

# Кросс-сборка Go-бинарей под разные ОС/архитектуры (доказывает кроссплатформенность)
cross:
	@mkdir -p $(BINARY)
	@echo "== linux/amd64 ==" && GOOS=linux GOARCH=amd64 go build -o $(BINARY)/zapret-lite-linux-amd64 ./cmd/zapret-lite/ && GOOS=linux GOARCH=amd64 go build -o $(BINARY)/tpws-lite-linux-amd64 ./cmd/tpws-lite/
	@echo "== windows/amd64 ==" && GOOS=windows GOARCH=amd64 go build -o $(BINARY)/zapret-lite-windows-amd64.exe ./cmd/zapret-lite/ && GOOS=windows GOARCH=amd64 go build -o $(BINARY)/tpws-lite-windows-amd64.exe ./cmd/tpws-lite/
	@echo "== darwin/arm64 ==" && GOOS=darwin GOARCH=arm64 go build -o $(BINARY)/zapret-lite-darwin-arm64 ./cmd/zapret-lite/ && GOOS=darwin GOARCH=arm64 go build -o $(BINARY)/tpws-lite-darwin-arm64 ./cmd/tpws-lite/
	@echo "Cross-build artifacts in $(BINARY)/"

test:
	go test ./...

build-linux:
	$(MAKE) -C cmd/nfqws-lite

build-win:
	$(MAKE) -C cmd/winws-lite

run-proxy: build
	./$(BINARY)/tpws-lite

clean:
	go clean ./...
	rm -f $(BINARY)/zapret-lite $(BINARY)/tpws-lite
	$(MAKE) -C cmd/nfqws-lite clean 2>/dev/null || true
	$(MAKE) -C cmd/winws-lite clean 2>/dev/null || true
