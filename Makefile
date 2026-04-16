.PHONY: build run clean

BINARY := dwn-service

build:
	go build -o $(BINARY) .

run:
	go run .

clean:
	rm -f $(BINARY)
