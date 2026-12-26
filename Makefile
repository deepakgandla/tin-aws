BINARY := tin-aws

.PHONY: build test fmt clean

build:
	go build -o $(BINARY) .

test:
	go test ./...

fmt:
	gofmt -w .

clean:
	rm -f $(BINARY) $(BINARY).exe
