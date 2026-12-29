@echo off
setlocal
cd /d "%~dp0"

echo [1/1] 构建 seedpace.exe ...
go build -trimpath -ldflags "-s -w" -o seedpace.exe .

if errorlevel 1 (
    echo 构建失败。
    exit /b 1
)

echo 构建完成: %~dp0seedpace.exe
endlocal
