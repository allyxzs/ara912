.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara912-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara912 demo

grafico:
	./bin/ara912 grafico assets/grafico.svg

serve:
	./bin/ara912 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara912 grafico /tmp/ara912-grafico-check.svg
	diff assets/grafico.svg /tmp/ara912-grafico-check.svg
	./bin/ara912 demo > /dev/null

clean:
	rm -f bin/.ara912-bin
