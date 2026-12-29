#!/usr/bin/env bash
# 交叉编译脚本：生成 Windows / Linux / macOS 单文件可执行程序。
# Windows 出中英文两个版本：-zh 内置中文译名，普通版不含。
set -euo pipefail
cd "$(dirname "$0")"

GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/seedpace-windows-amd64.exe .
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -tags zh -o dist/seedpace-windows-amd64-zh.exe .
GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/seedpace-linux-amd64 .
GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o dist/seedpace-darwin-arm64 .

echo "构建完成，产物位于 dist/"
