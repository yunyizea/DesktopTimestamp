@echo off
setlocal
pushd "%~dp0" || exit /b 1
where go.exe >nul 2>nul
if errorlevel 1 (
    echo Go was not found. Install it from https://go.dev/dl/ and run this file again.
    popd
    exit /b 1
)
set "GOOS=windows"
set "CGO_ENABLED=0"
go build -trimpath -ldflags="-s -w -H=windowsgui" -o DesktopTimestamp.exe .
if errorlevel 1 (
    popd
    exit /b 1
)
echo Built DesktopTimestamp.exe
popd
