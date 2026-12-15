.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara636-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara636 demo

grafico:
	./bin/ara636 grafico assets/grafico.svg

serve:
	./bin/ara636 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara636 grafico /tmp/ara636-grafico-check.svg
	diff assets/grafico.svg /tmp/ara636-grafico-check.svg
	./bin/ara636 demo > /dev/null
	./bin/ara636 registrar exemplo/ligacao-exemplo.json > /dev/null
	./bin/ara636 registrar exemplo/transcricao-exemplo.txt --json > /dev/null

clean:
	rm -f bin/.ara636-bin
