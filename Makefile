.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1576-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1576 demo
grafico:
	./bin/ara1576 grafico assets/grafico.svg
serve:
	./bin/ara1576 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1576 grafico /tmp/ara1576-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1576-grafico-check.svg
	./bin/ara1576 demo > /dev/null
	./bin/ara1576 audit exemplo/audit.json > /dev/null
clean:
	rm -f bin/.ara1576-bin
