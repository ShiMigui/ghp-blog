GHP_BIN ?= ghp
PORT ?= 3000

.PHONY: css build run test race verify vet fmt docker-up docker-down

css:
	npm ci
	npm run build:css

build: css
	printf '\n' | $(GHP_BIN) build -p . -e app -o build/app

run: build
	APP_PORT=$(PORT) ./build/app

vet:
	go vet ./...

test:
	go test ./...
	go test -race ./...

fmt:
	gofmt -w .

verify: fmt vet test build

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down
