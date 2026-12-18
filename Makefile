.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1488-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1488 demo
grafico:
	./bin/ara1488 grafico assets/grafico.svg
serve:
	./bin/ara1488 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1488 grafico /tmp/ara1488-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1488-grafico-check.svg
	./bin/ara1488 demo > /dev/null
	./bin/ara1488 atlas exemplo/women.json > /dev/null
clean:
	rm -f bin/.ara1488-bin
