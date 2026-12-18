.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1860-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1860 demo
grafico:
	./bin/ara1860 grafico assets/grafico.svg
serve:
	./bin/ara1860 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1860 grafico /tmp/ara1860-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1860-grafico-check.svg
	./bin/ara1860 demo > /dev/null
	./bin/ara1860 plan exemplo/cruise.json > /dev/null
clean:
	rm -f bin/.ara1860-bin
