# Makefile

.PHONY: build test release clean

build:
	@echo "Building server..."
	@go build -o output/server cmd/server/main.go
	@echo "Building client..."
	@go build -o output/client cmd/client/main.go
	@echo "Build completed!"

test:
	@echo "Running tests..."
	@go test ./...
	@echo "Test completed!"

release:
	@echo "Releasing..."
	@./scripts/release.sh $(VERSION)
	@echo "Release completed!"

clean:
	@echo "Cleaning..."
	@rm -rf output
	@echo "Clean completed!"
