APP := repo-tree
DIST := dist
TARGETS := \
	linux/amd64 \
	linux/arm64 \
	darwin/amd64 \
	darwin/arm64 \
	windows/amd64 \
	windows/arm64

.PHONY: all build test vet clean dist

all: vet test build

build:
	go build -trimpath -o $(APP) .

vet:
	go vet ./...

test:
	go test -race ./...

dist:
	@mkdir -p $(DIST)
	@for target in $(TARGETS); do \
		os=$${target%/*}; \
		arch=$${target#*/}; \
		ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		echo "Building $(DIST)/$(APP)-$$os-$$arch$$ext"; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(DIST)/$(APP)-$$os-$$arch$$ext .; \
	done

clean:
	rm -rf $(APP) $(APP).exe $(DIST)
