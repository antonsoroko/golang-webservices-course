all: build generate test

test: generate
	go test -v

build:
	go build -o handlers_generator handlers_gen/*
	chmod +x handlers_generator

generate: build
	./handlers_generator api.go api_handlers.go
	gofmt -w api_handlers.go

clean:
	rm -f handlers_generator api_handlers.go

.SILENT: all test build
