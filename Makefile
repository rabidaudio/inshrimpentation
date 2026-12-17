all: assets update

assets:
	cd frontend && \
	npm install && \
	npm run build

update:
	./bin/gok.sh update

test:
	go test ./...

.PHONY: update assets test
