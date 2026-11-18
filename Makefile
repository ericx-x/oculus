BINARY_DIR=./bin/
BINARY_NAME=$(BINARY_DIR)oculus

GOCC=go
GOBUILD=$(GOCC) build --compiler=gc
GOCLEAN=$(GOCC) clean
GOTEST=$(GOCC) test
GOGET=$(GOCC) get

.PHONY: build

build:
	@$(GOBUILD) -o $(BINARY_NAME) ./core/oculus/

# Build in silence
run: build
	@$(BINARY_NAME) run

test:
	$(GOTEST) -v ./...

clean:
	$(GOCLEAN)
	rm -f $(BINARY_DIR)*

deps:
	$(GOGET) -v ./...

build-all:
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-linux-amd64 ./core/oculus/
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-windows-amd64.exe ./core/oculus/
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-darwin-amd64 ./core/oculus/
