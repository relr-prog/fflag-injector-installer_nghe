@echo off
echo Building FFlag Injector...
go mod tidy
go build -ldflags="-H windowsgui" -o fflag-injector.exe main.go
echo Done! Run fflag-injector.exe
pause