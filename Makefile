.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara485-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara485 demo

grafico:
	./bin/ara485 grafico assets/grafico.svg

serve:
	./bin/ara485 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara485 grafico /tmp/ara485-grafico-check.svg
	diff assets/grafico.svg /tmp/ara485-grafico-check.svg
	./bin/ara485 demo > /dev/null

clean:
	rm -f bin/.ara485-bin
