# Define directories and files
BIN_DIR := bin
DATA_DIR := $(BIN_DIR)\data
WINDOWS_OUTPUT := $(BIN_DIR)\paserver.exe
LINUX_OUTPUT := $(BIN_DIR)\paserver
FIELDS_DAT := data\fields.dat
FUNCTIONS_DAT := data\functions.dat

# Phony targets
.PHONY: run build build-windows build-linux clean

# Default target
run: build
	@$(WINDOWS_OUTPUT)

# Build targets
build: build-windows

build-windows: $(WINDOWS_OUTPUT) | $(BIN_DIR) $(DATA_DIR)
	@if not exist $(DATA_DIR)\fields.dat copy $(FIELDS_DAT) $(DATA_DIR)
	@if not exist $(DATA_DIR)\functions.dat copy $(FUNCTIONS_DAT) $(DATA_DIR)

$(WINDOWS_OUTPUT): .\cmd\paserver
	@go build -o $(WINDOWS_OUTPUT) .\cmd\paserver

build-linux: $(LINUX_OUTPUT) | $(BIN_DIR) $(DATA_DIR)
	@if not exist $(DATA_DIR)\fields.dat copy $(FIELDS_DAT) $(DATA_DIR)
	@if not exist $(DATA_DIR)\functions.dat copy $(FUNCTIONS_DAT) $(DATA_DIR)

$(LINUX_OUTPUT): .\cmd\paserver
	@set GOOS=linux
	@set GOARCH=amd64
	@go build -o $(LINUX_OUTPUT) .\cmd\paserver

# Directory targets
$(BIN_DIR):
	@mkdir $(BIN_DIR)

$(DATA_DIR): | $(BIN_DIR)
	@mkdir $(DATA_DIR)

# Clean target
clean:
	@if exist $(BIN_DIR) (rmdir /s /q $(BIN_DIR))