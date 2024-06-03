# Define directories and files
BIN_DIR := bin
DATA_DIR := $(BIN_DIR)\data
WINDOWS_OUTPUT := $(BIN_DIR)\paserver.exe
LINUX_OUTPUT := $(BIN_DIR)\paserver
FIELDS_DAT := data\fields.dat
FUNCTIONS_DAT := data\functions.dat
DOCKER_COMPOSE := .docker\docker-compose.yml

# Phony targets
.PHONY: run build build-windows build-linux clean docker-up docker-down

# Default target
run: build
	@$(WINDOWS_OUTPUT)

docker-up:
	@docker-compose -f $(DOCKER_COMPOSE) up -d

docker-down:
	@docker-compose -f $(DOCKER_COMPOSE) down

# Build targets
build: build-windows

build-windows: clean-windows | $(BIN_DIR) $(DATA_DIR)
	@go build -o $(WINDOWS_OUTPUT) .\cmd\paserver
	@if not exist $(DATA_DIR)\fields.dat copy $(FIELDS_DAT) $(DATA_DIR)
	@if not exist $(DATA_DIR)\functions.dat copy $(FUNCTIONS_DAT) $(DATA_DIR)

build-linux: clean-linux | $(BIN_DIR) $(DATA_DIR)
	@set GOOS=linux
	@set GOARCH=amd64
	@go build -o $(LINUX_OUTPUT) .\cmd\paserver
	@if not exist $(DATA_DIR)\fields.dat copy $(FIELDS_DAT) $(DATA_DIR)
	@if not exist $(DATA_DIR)\functions.dat copy $(FUNCTIONS_DAT) $(DATA_DIR)

# Clean targets
clean-windows:
	@if exist $(WINDOWS_OUTPUT) (del /q $(WINDOWS_OUTPUT))
# @if exist $(DATA_DIR)\fields.dat (del /q $(DATA_DIR)\fields.dat)
# @if exist $(DATA_DIR)\functions.dat (del /q $(DATA_DIR)\functions.dat)

clean-linux:
	@if exist $(LINUX_OUTPUT) (rm -f $(LINUX_OUTPUT))
# @if exist $(DATA_DIR)\fields.dat (rm -f $(DATA_DIR)\fields.dat)
# @if exist $(DATA_DIR)\functions.dat (rm -f $(DATA_DIR)\functions.dat)

# Directory targets
$(BIN_DIR):
	@mkdir $(BIN_DIR)

$(DATA_DIR): | $(BIN_DIR)
	@mkdir $(DATA_DIR)

# Clean all
clean:
	@if exist $(BIN_DIR) (rmdir /s /q $(BIN_DIR))
