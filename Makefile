BINARY := port-app

.PHONY: build test clean

build:
	go build -o ./bin/$(BINARY) .

test:
	go test ./...

clean:
	rm -f $(BINARY)
