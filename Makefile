.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara1018-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1018 demo

grafico:
	./bin/ara1018 grafico assets/grafico.svg

serve:
	./bin/ara1018 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara1018 grafico /tmp/ara1018-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1018-grafico-check.svg
	./bin/ara1018 demo > /dev/null
	./bin/ara1018 demo --lang pt > /dev/null
	./bin/ara1018 demo --lang es > /dev/null
	./bin/ara1018 assess exemplo/cenario.json > /dev/null
	./bin/ara1018 --version

clean:
	rm -f bin/.ara1018-bin
