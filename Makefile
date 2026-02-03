.PHONY: run build build-all bundle clean

# Need to check if GO_SRC_TAR and UI_SRC_TAR and other variables are set
GO_SRC_TAR=chinotes_go_src.tar.gz
UI_SRC_TAR=chinotes_ui_src.tar.gz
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
	CGO_ENABLED=0 go build -tags fts5 -o $(BINARY_NAME) main.go

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags fts5 -o chi-notes-server-linux-amd64 main.go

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

tar-go-src:
	tar -czvf $(GO_SRC_TAR) \
	go.mod \
	go.sum \
	.env \
	main.go \
	config.json \
	internal/ \
	cmd/ \
	config/ \
	scripts/
	@echo "Source tar created: $(GO_SRC_TAR)"

tar-ui-src:
	tar -czvf $(UI_SRC_TAR) \
	chi-notes-next/app \
	chi-notes-next/components \
	chi-notes-next/context \
	chi-notes-next/lib \
	chi-notes-next/public \
	chi-notes-next/eslint.config.mjs \
	chi-notes-next/next.config.ts \
	chi-notes-next/next-env.d.ts \
	chi-notes-next/package-lock.json \
	chi-notes-next/package.json \
	chi-notes-next/postcss.config.mjs \
	chi-notes-next/tsconfig.json
	@echo "UI source tar created: $(UI_SRC_TAR)"

tar-all-linux: build-linux tar-ui-src
	tar -czvf deployment-payload.tar.gz chi-notes-server-linux-amd64 config.json .env $(UI_SRC_TAR) scripts/deploy/
	@echo "Linux deployment payload created: deployment-payload.tar.gz"

clean:
	rm -rf $(BUILD_DIR) $(DIST_DIR) $(BINARY_NAME) release.tar.gz

local-deploy: clean bundle
	rm -rf $(LOCAL_DEPLOYMENT_DIR)
	mkdir -p $(LOCAL_DEPLOYMENT_DIR)
	tar -xzvf release.tar.gz -C $(LOCAL_DEPLOYMENT_DIR)
	@echo "Deployed to $(LOCAL_DEPLOYMENT_DIR)"

