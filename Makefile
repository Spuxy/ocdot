.PHONY: tidy
tidy:
	go mod tidy

.PHONY: debug
debug:
	dlv debug --headless --api-version=2 --listen=127.0.0.1:43000 .