.PHONY: run build build-all bundle clean

BINARY_NAME=server
CLIENT_BINARY_NAME=client
BUILD_DIR=build
DIST_DIR=dist
LOCAL_DEPLOYMENT_DIR ?= ~/projects/temp/deployment_2026


run-load-test:
	go run ./cmd/test-client/main.go

run:
	go run -tags fts5 main.go

build:
	go build -tags fts5 -o $(BINARY_NAME) main.go

build-client:
	go build -o $(CLIENT_BINARY_NAME) ./cmd/client

build-all:
	mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -tags fts5 -o $(BUILD_DIR)/linux_amd64/$(BINARY_NAME) main.go
	GOOS=windows GOARCH=amd64 go build -tags fts5 -o $(BUILD_DIR)/windows_amd64/$(BINARY_NAME).exe main.go
	GOOS=darwin GOARCH=amd64 go build -tags fts5 -o $(BUILD_DIR)/darwin_amd64/$(BINARY_NAME) main.go
	GOOS=darwin GOARCH=arm64 go build -tags fts5 -o $(BUILD_DIR)/darwin_arm64/$(BINARY_NAME) main.go

bundle: build
	rm -rf $(DIST_DIR)
	mkdir -p $(DIST_DIR)
	cp $(BINARY_NAME) $(DIST_DIR)/
	cp -r web $(DIST_DIR)/
	cp config.json $(DIST_DIR)/
	cp .env $(DIST_DIR)/
	mkdir -p $(DIST_DIR)/data
	tar -czvf release.tar.gz -C $(DIST_DIR) .
	@echo "Bundle created: release.tar.gz"

clean:
	rm -rf $(BUILD_DIR) $(DIST_DIR) $(BINARY_NAME) release.tar.gz

local-deploy: clean bundle
	rm -rf $(LOCAL_DEPLOYMENT_DIR)
	mkdir -p $(LOCAL_DEPLOYMENT_DIR)
	tar -xzvf release.tar.gz -C $(LOCAL_DEPLOYMENT_DIR)
	@echo "Deployed to $(LOCAL_DEPLOYMENT_DIR)"

