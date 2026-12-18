.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1472-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1472 demo
grafico:
	./bin/ara1472 grafico assets/grafico.svg
serve:
	./bin/ara1472 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1472 grafico /tmp/ara1472-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1472-grafico-check.svg
	./bin/ara1472 demo > /dev/null
	./bin/ara1472 observe exemplo/observacoes.json > /dev/null
clean:
	rm -f bin/.ara1472-bin
