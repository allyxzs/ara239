.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara239-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara239 demo

grafico:
	./bin/ara239 grafico assets/grafico.svg

serve:
	./bin/ara239 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara239 grafico /tmp/ara239-grafico-check.svg
	diff assets/grafico.svg /tmp/ara239-grafico-check.svg
	./bin/ara239 demo > /dev/null
	./bin/ara239 analisar exemplo/grade-exemplo.json > /dev/null

clean:
	rm -f bin/.ara239-bin
