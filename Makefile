.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara848-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara848 demo

grafico:
	./bin/ara848 grafico assets/grafico.svg

serve:
	./bin/ara848 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara848 grafico /tmp/ara848-grafico-check.svg
	diff assets/grafico.svg /tmp/ara848-grafico-check.svg
	./bin/ara848 demo > /dev/null
	./bin/ara848 restaurar exemplo/foto-demo.json > /dev/null

clean:
	rm -f bin/.ara848-bin
