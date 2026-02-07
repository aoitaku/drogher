#!/bin/bash
set -e

echo "🚧 Building Drogher..."

# binディレクトリを作成（なければ）
mkdir -p bin

# binフォルダの中に出力する
go build -o bin/drogher.exe ./cmd/drogher

echo "✅ Build success: ./bin/drogher.exe"
