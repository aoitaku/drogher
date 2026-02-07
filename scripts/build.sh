#!/bin/bash
set -e

echo "🚧 Building Drogher..."

# binディレクトリを作成
mkdir -p bin

# Gitの情報を取得
# タグがあれば "v1.0.0"、なければコミットハッシュなどが取れる
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "unknown")
REVISION=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

echo "ℹ️  Version:  $VERSION"
echo "ℹ️  Revision: $REVISION"

# ビルド実行
# -ldflags で mainパッケージの変数 (version, revision) を上書きする
# -s -w はデバッグ情報を削ってバイナリサイズを小さくするオプショナルな設定
go build -ldflags "-s -w -X main.version=$VERSION -X main.revision=$REVISION" -o bin/drogher.exe ./cmd/drogher

echo "✅ Build success: ./bin/drogher.exe"
