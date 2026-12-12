@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (
  echo Install Go 1.23 or newer from https://go.dev/dl/ and run again.
  exit /b 1
)
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64
if not exist dist mkdir dist
go build -buildvcs=false -trimpath -ldflags "-s -w -H windowsgui" -o dist\LexiB.exe .
if errorlevel 1 exit /b 1
echo Created dist\LexiB.exe ^(uses local data/^).
endlocal
