BINARY   := bin/bot
LINUX    := bin/bot-linux
CMD      := ./cmd/bot

.PHONY: run build build-linux backup deploy tidy clean help

## run: start locally in sandbox mode (no token or DB required)
run:
	SANDBOX=true go run $(CMD)

## build: compile binary for the current OS
build:
	mkdir -p bin
	go build -o $(BINARY) $(CMD)

## build-linux: cross-compile for Linux amd64 (for server deploy)
build-linux:
	mkdir -p bin
	GOOS=linux GOARCH=amd64 go build -o $(LINUX) $(CMD)

## backup: copy the server DB next to the original, safe while the bot runs
##   usage: make backup SERVER=user@your-server-ip
backup:
	@if [ -z "$(SERVER)" ]; then echo "usage: make backup SERVER=user@host"; exit 1; fi
	ssh $(SERVER) python3 - < scripts/backup_db.py

## deploy: build for Linux and scp to the server, then restart the service
##   usage: make deploy SERVER=user@your-server-ip
deploy: build-linux
	@if [ -z "$(SERVER)" ]; then echo "usage: make deploy SERVER=user@host"; exit 1; fi
	scp $(LINUX) $(SERVER):/tmp/bot-new
	scp weekly-planner.service $(SERVER):/tmp/weekly-planner.service
	ssh $(SERVER) "sudo mv /tmp/bot-new /usr/local/bin/weekly-planner-bot && \
		sudo restorecon /usr/local/bin/weekly-planner-bot && \
		sudo mv /tmp/weekly-planner.service /etc/systemd/system/weekly-planner.service && \
		sudo restorecon /etc/systemd/system/weekly-planner.service && \
		sudo systemctl daemon-reload && \
		sudo systemctl enable weekly-planner && sudo systemctl restart weekly-planner"

## tidy: tidy go modules
tidy:
	go mod tidy

## clean: remove build artifacts
clean:
	rm -rf bin/

## help: list available targets
help:
	@grep -E '^## ' Makefile | sed 's/## //'
