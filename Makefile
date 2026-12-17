.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1136-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1136 demo
grafico:
	./bin/ara1136 grafico assets/grafico.svg
serve:
	./bin/ara1136 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1136 grafico /tmp/ara1136-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1136-grafico-check.svg
	./bin/ara1136 demo > /dev/null
	./bin/ara1136 guide exemplo/sintomas.json > /dev/null
clean:
	rm -f bin/.ara1136-bin
