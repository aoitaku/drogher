# Drogher (ドロガー) 🐂

Dropbox のフォルダを Git リポジトリへ一方通行で同期し、自動コミットするツールです。
ゲーム制作など、バージョン管理されていない共有フォルダを Git でバックアップするために作られました。

## Features

- ✨ **One-Way Sync**: Dropbox (Src) -> Git Repo (Dst) へ完全同期（削除も反映）。
- 🗑️ **Ignore Garbage**: `desktop.ini`, `.DS_Store`, `~$...` などのゴミファイルを自動除外。
- ⚙️ **Configurable**: 引数なしで実行すると `drogher.toml` を自動読み込み。
- ⚓ **Git Automation**: 変更があった時だけ `git add .` -> `git commit` を実行。
- 📦 **LFS Support**: バイナリファイル（png, psd, mp3, exe...）を自動で LFS 対象に設定。

## Installation

```bash
go install [github.com/yourname/drogher/cmd/drogher@latest](https://github.com/yourname/drogher/cmd/drogher@latest)
```

## Usage

### 1. 初回セットアップ (Initialize)

引数で同期元と同期先を指定して実行します。
同時に設定ファイル `drogher.toml` が生成されます。

```bash
drogher -src "C:\Users\Me\Dropbox\MyGame" -dst "C:\Dev\MyGame-Git"
```

### 2. 普段の同期 (Daily Use)

設定ファイルがあるフォルダで、コマンドを叩くだけです。

```bash
drogher
```

### 3. バッチ処理

タスクスケジューラや cron に登録して定期実行させることも可能です。

```bash
# ログをファイルに残す例
drogher >> sync.log 2>&1
```

## Development

### Test

Windows / Mac / Linux 互換のテストが含まれています。

```bash
go test -v ./...
```

### Build

```bash
./scripts/build.sh
# output: bin/drogher.exe
```
