all: assets update

assets:
	cd frontend && \
	npm install && \
	npm run build

update:
	./bin/gok.sh update

test: lint
	go test ./...

lint:
	cd frontend && npm run lint
	go vet ./...

.PHONY: update assets test lint
