.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1556-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1556 demo
grafico:
	./bin/ara1556 grafico assets/grafico.svg
serve:
	./bin/ara1556 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1556 grafico /tmp/ara1556-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1556-grafico-check.svg
	./bin/ara1556 demo > /dev/null
	./bin/ara1556 track exemplo/petition.json > /dev/null
clean:
	rm -f bin/.ara1556-bin
