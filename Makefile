run: build
	@bin\paserver.exe

build: build-windows

build-windows:
	@go build -o bin\paserver.exe .\cmd\paserver
	@if not exist bin mkdir bin
	@if not exist bin\data mkdir bin\data
	@if not exist bin\data\fields.dat copy data\fields.dat bin\data
	@if not exist bin\data\functions.dat copy data\functions.dat bin\data

build-linux:
	@set GOOS=linux
	@set GOARCH=amd64
	@go build -o bin\paserver .\cmd\paserver
	@if not exist bin mkdir bin
	@if not exist bin\data mkdir bin\data
	@if not exist bin\data\fields.dat copy data\fields.dat bin\data
	@if not exist bin\data\functions.dat copy data\functions.dat bin\data

clean:
	@if exist bin (rmdir /s /q bin)

.PHONY: run build build-windows build-linux clean
