BINARY_NAME=./bin/oculus

GOCC=go
GOBUILD=$(GOCC) build --compiler=gc
GOCLEAN=$(GOCC) clean
GOTEST=$(GOCC) test
GOGET=$(GOCC) get

.PHONY: build

build:
	@$(GOBUILD) -o $(BINARY_NAME) ./core/oculus/

run: build
	@./bin/oculus run

test:
	$(GOTEST) -v ./...

clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)

deps:
	$(GOGET) -v ./...

build-all:
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-linux-amd64 ./core/oculus/
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-windows-amd64.exe ./core/oculus/
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-darwin-amd64 ./core/oculus/
