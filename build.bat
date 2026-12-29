@echo off
setlocal
cd /d "%~dp0"

echo [1/2] 构建英文版 seedpace.exe ...
go build -trimpath -ldflags "-s -w" -o seedpace.exe .
if errorlevel 1 goto fail

echo [2/2] 构建中文版 seedpace-zh.exe ...
go build -trimpath -ldflags "-s -w" -tags zh -o seedpace-zh.exe .
if errorlevel 1 goto fail

echo 构建完成: seedpace.exe (英文), seedpace-zh.exe (中文)
exit /b 0

:fail
echo 构建失败。
exit /b 1
